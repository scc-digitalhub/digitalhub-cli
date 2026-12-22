// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package portforward

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"dhcli/environment"
	"dhcli/handlers/utils"

	"github.com/gorilla/websocket"
)

// TCP forwarding: every local connection is carried by its own tunnel, a WebSocket connection to
// the proxy's tunnel host speaking dh-tcp.v1 (see the proxy's docs/tunnel-protocol.md). It needs
// a proxy that serves TCP tunnels (digitalhub-proxy 1.0 or later, with tunnels enabled); the HTTP
// forward (Run) works with every proxy version.

const (
	tunnelSubprotocol = "dh-tcp.v1"
	tunnelPath        = "/v1/tcp"
	// tunnelTokenMargin: a token expiring sooner is renewed before a tunnel opens. A tunnel ends
	// when the token it was opened with expires.
	tunnelTokenMargin = 5 * time.Minute
	handshakeTimeout  = 30 * time.Second
	drainingRetries   = 3
	drainingDelay     = time.Second
	shutdownWait      = 5 * time.Second
	errorBodyLimit    = 1024
)

// tcpForward is a running TCP forward.
type tcpForward struct {
	resolve  Resolver
	port     int    // the service port
	scheme   string // scheme of the proxy endpoint: https or http
	endpoint string // host[:port] of the tunnel endpoint: tunnel.<proxy endpoint>

	mu      sync.Mutex // guards tokens and service, and serializes Viper access
	tokens  *environment.TokenSource
	service ServiceInfo
}

// RunTCP forwards a local TCP port to port o.TCP of the service resolve returns, until ctx is
// done.
func RunTCP(ctx context.Context, env *environment.Env, resolve Resolver, o Options) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	logger := utils.GetGlobalLogger()

	if o.TCP < 1 || o.TCP > 65535 {
		return fmt.Errorf("invalid service port %d", o.TCP)
	}
	if o.Port < 0 || o.Port > 65535 {
		return fmt.Errorf("invalid local port %d", o.Port)
	}
	var addresses []string
	if !o.Stdio {
		var err error
		if addresses, err = tcpListenAddresses(o.Address, o.AllowRemoteBind); err != nil {
			return err
		}
	}
	f := &tcpForward{resolve: resolve, port: o.TCP}
	var err error
	if f.scheme, f.endpoint, err = tunnelEndpoint(env.ProxyURL()); err != nil {
		return err
	}

	f.tokens = environment.NewTokenSourceWithMargin(tunnelTokenMargin)
	if _, err := f.tokens.Token(); err != nil {
		return fmt.Errorf("authorization token not available: %w", err)
	}
	if err := refreshServiceInfo(ctx, &f.service, resolve); err != nil {
		return err
	}
	target, err := f.target(ctx)
	if err != nil {
		return err
	}
	if err := checkTunnels(ctx, f.scheme, f.endpoint); err != nil {
		return err
	}
	if o.Stdio {
		return f.stdio(ctx)
	}

	listeners, err := utils.ListenSamePort(addresses, o.Port)
	if err != nil {
		return err
	}
	for _, ln := range listeners {
		logger.Success(fmt.Sprintf("Port-forward listening on %s, forwarding to %s", ln.Addr(), target))
	}
	if ip := listeners[0].Addr().(*net.TCPAddr).IP; !ip.IsLoopback() {
		logger.Error(fmt.Sprintf("Listening on %s: other hosts that can reach this address use the service with your credentials", ip))
	}

	var wg sync.WaitGroup
	for _, ln := range listeners {
		wg.Go(func() { f.serve(ctx, ln, &wg) })
	}
	<-ctx.Done()
	logger.Info("Shutting down port-forward...")
	for _, ln := range listeners {
		ln.Close()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(shutdownWait):
	}
	return nil
}

// serve accepts connections on ln until it is closed, each one on its own tunnel.
func (f *tcpForward) serve(ctx context.Context, ln net.Listener, wg *sync.WaitGroup) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			utils.GetGlobalLogger().Error(fmt.Sprintf("accept on %s: %v", ln.Addr(), err))
			time.Sleep(100 * time.Millisecond) // e.g. out of file descriptors
			continue
		}
		wg.Go(func() { f.handle(ctx, conn) })
	}
}

// handle carries one local connection over a new tunnel.
func (f *tcpForward) handle(ctx context.Context, local net.Conn) {
	defer local.Close()
	logger := utils.GetGlobalLogger()
	from := local.RemoteAddr().String()

	ws, target, token, err := f.open(ctx)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error(fmt.Sprintf("%s: %v", from, err))
		}
		return
	}
	f.announce(from, target, token)

	err = pump(ctx, ws, local)
	switch {
	case ctx.Err() != nil:
	case err != nil:
		logger.Error(fmt.Sprintf("%s → %s: %v", from, target, err))
	default:
		logger.Info(fmt.Sprintf("%s → %s: closed", from, target))
	}
}

// stdio carries stdin and stdout over one tunnel, for SSH's ProxyCommand: stdout carries only
// the stream, the logs go to stderr. It returns why the session ended; nil for a normal end.
func (f *tcpForward) stdio(ctx context.Context) error {
	ws, target, token, err := f.open(ctx)
	if err != nil {
		return err
	}
	f.announce("stdio", target, token)
	if err := pump(ctx, ws, stdioConn{}); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

// stdioConn is stdin and stdout as one connection. Close closes stdin only, to stop reading it;
// stdout is closed when the process ends.
type stdioConn struct{}

func (stdioConn) Read(b []byte) (int, error)  { return os.Stdin.Read(b) }
func (stdioConn) Write(b []byte) (int, error) { return os.Stdout.Write(b) }
func (stdioConn) Close() error                { return os.Stdin.Close() }

// announce prints that a tunnel opened, and when its session ends: when the token it was opened
// with expires. Little time left is a warning.
func (f *tcpForward) announce(from, target, token string) {
	logger := utils.GetGlobalLogger()
	end := sessionEnd(token, f.expiresAt())
	logger.Success(fmt.Sprintf("%s → %s%s", from, target, describeEnd(end)))
	if left := time.Until(end); !end.IsZero() && left < tunnelTokenMargin {
		logger.Warn(fmt.Sprintf("%s: the session ends in %s, when the credentials it was opened with expire; a new connection opens with renewed ones", from, roundLeft(left)))
	}
}

// open opens a tunnel to the service with the current token. After a 401 it renews the token
// and tries once more; a proxy instance that is draining is retried after a short delay.
func (f *tcpForward) open(ctx context.Context) (*websocket.Conn, string, string, error) {
	token, err := f.token("")
	if err != nil {
		return nil, "", "", err
	}
	target, err := f.target(ctx)
	if err != nil {
		return nil, "", "", err
	}
	renewed, draining := false, 0
	for {
		ws, resp, err := f.dial(ctx, target, token)
		if err == nil {
			return ws, target, token, nil
		}
		if resp == nil {
			return nil, "", "", err
		}
		switch {
		case resp.StatusCode == http.StatusUnauthorized && !renewed:
			renewed = true
			if token, err = f.token(token); err != nil {
				return nil, "", "", err
			}
			continue
		case resp.StatusCode == http.StatusServiceUnavailable &&
			resp.Header.Get("X-DH-Tunnel-Error") == "draining" && draining < drainingRetries:
			draining++
			select {
			case <-ctx.Done():
				return nil, "", "", ctx.Err()
			case <-time.After(drainingDelay):
			}
			continue
		}
		return nil, "", "", refusal(resp, target)
	}
}

// dial opens one tunnel. A response other than a 101 selecting dh-tcp.v1 is an error; resp is
// the proxy's answer when there was one.
func (f *tcpForward) dial(ctx context.Context, target, token string) (*websocket.Conn, *http.Response, error) {
	dialer := websocket.Dialer{
		Proxy:            http.ProxyFromEnvironment, // HTTPS_PROXY / NO_PROXY
		HandshakeTimeout: handshakeTimeout,
		Subprotocols:     []string{tunnelSubprotocol},
		WriteBufferSize:  maxMessage, // a message of up to maxMessage goes out as one frame
		// EnableCompression stays false: no permessage-deflate.
	}
	u := wsScheme(f.scheme) + "://" + f.endpoint + tunnelPath + "?target=" + url.QueryEscape(target)
	ws, resp, err := dialer.DialContext(ctx, u, http.Header{
		"Authorization": {"Bearer " + token},
		"User-Agent":    {utils.UserAgent()},
	})
	if err != nil {
		if resp != nil && resp.StatusCode != http.StatusSwitchingProtocols {
			return nil, resp, err
		}
		return nil, nil, fmt.Errorf("tunnel to %s: %w", target, err)
	}
	if ws.Subprotocol() != tunnelSubprotocol {
		ws.Close()
		return nil, nil, fmt.Errorf("%s is not a %s tunnel endpoint: the proxy does not support TCP tunnels", f.endpoint, tunnelSubprotocol)
	}
	return ws, nil, nil
}

// token returns the token for a new tunnel. rejected is a token the proxy refused: it is renewed,
// unless another tunnel refused with it renewed it already.
func (f *tcpForward) token(rejected string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rejected != "" {
		f.tokens.Invalidate(rejected)
	}
	token, err := f.tokens.Token()
	if err != nil {
		return "", fmt.Errorf("%w (dhcli login)", err)
	}
	return token, nil
}

func (f *tcpForward) expiresAt() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.tokens.ExpiresAt()
}

// target returns <service host>:<port>, resolving the service again when the last resolution
// is stale: the service may move.
func (f *tcpForward) target(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if time.Since(f.service.FetchedAt) > cacheRefreshInterval {
		if err := refreshServiceInfo(ctx, &f.service, f.resolve); err != nil {
			return "", err
		}
	}
	u, err := url.Parse(f.service.BaseURL)
	if err != nil || u.Hostname() == "" {
		return "", fmt.Errorf("invalid service URL %q", f.service.BaseURL)
	}
	return net.JoinHostPort(u.Hostname(), strconv.Itoa(f.port)), nil
}

// refusal explains a tunnel the proxy refused.
func refusal(resp *http.Response, target string) error {
	body := ""
	if resp.Body != nil {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyLimit))
		body = strings.TrimSpace(printable(b))
	}
	switch reason := resp.Header.Get("X-DH-Tunnel-Error"); {
	case resp.StatusCode == http.StatusServiceUnavailable && reason == "disabled":
		return errors.New("TCP tunnels are disabled on this proxy")
	case resp.StatusCode == http.StatusServiceUnavailable && reason == "capacity":
		return errors.New("the proxy has no capacity for another tunnel: try again later")
	case resp.StatusCode == http.StatusServiceUnavailable && reason == "draining":
		return errors.New("the proxy is restarting: try again")
	case resp.StatusCode == http.StatusServiceUnavailable && reason == "target-unreachable":
		return fmt.Errorf("%s is not reachable: the service may not be running, or nothing listens on that port", target)
	case resp.StatusCode == http.StatusUnauthorized:
		return errors.New("the proxy refused the credentials: log in again (dhcli login)")
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("the proxy has no %s endpoint: it does not support TCP tunnels (%s)", tunnelPath, tunnelSubprotocol)
	}
	if body == "" {
		return fmt.Errorf("tunnel to %s refused: %s", target, resp.Status)
	}
	return fmt.Errorf("tunnel to %s refused: %s: %s", target, resp.Status, body)
}

// checkTunnels asks the tunnel endpoint, without credentials, whether it serves tunnels: a proxy
// serving them answers 401 (a bearer token is required), or 503 with its reason. Anything else
// means the proxy doesn't serve TCP tunnels, and the forward stops before listening.
func checkTunnels(ctx context.Context, scheme, endpoint string) error {
	unsupported := func(detail string) error {
		return fmt.Errorf("the proxy does not serve TCP tunnels (%s, digitalhub-proxy 1.0 or later): %s; the HTTP port-forward (without --tcp) still works", tunnelSubprotocol, detail)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, scheme+"://"+endpoint+tunnelPath, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", utils.UserAgent())
	client := &http.Client{
		Timeout:       handshakeTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return unsupported(fmt.Sprintf("%s does not resolve", dnsErr.Name))
		}
		return fmt.Errorf("cannot reach the tunnel endpoint %s: %w", endpoint, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, errorBodyLimit))

	reason := resp.Header.Get("X-DH-Tunnel-Error")
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil
	case resp.StatusCode == http.StatusServiceUnavailable && reason == "disabled":
		return errors.New("TCP tunnels are disabled on this proxy")
	case resp.StatusCode == http.StatusServiceUnavailable && reason != "":
		return nil // capacity, draining: a tunnel may still open, or tells why not
	case resp.StatusCode >= 500:
		// Without a tunnel reason the answer came from elsewhere on the path: a front end with no
		// route for the tunnel host answers so too.
		return fmt.Errorf("the tunnel endpoint %s answered %s, without a tunnel error reason: the proxy does not serve TCP tunnels (%s, digitalhub-proxy 1.0 or later), or it is unavailable: try again later", endpoint, resp.Status, tunnelSubprotocol)
	}
	return unsupported(fmt.Sprintf("%s answered %s", endpoint, resp.Status))
}

// tunnelEndpoint returns the scheme of the proxy endpoint and the host of its tunnel endpoint:
// tunnel.<proxy host>, with the proxy's port.
func tunnelEndpoint(proxyURL string) (string, string, error) {
	if proxyURL == "" {
		return "", "", errors.New("the environment has no proxy configured")
	}
	u, err := url.Parse(proxyURL)
	if err != nil {
		return "", "", fmt.Errorf("invalid proxy URL: %w", err)
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
		return "", "", fmt.Errorf("invalid proxy URL %q", proxyURL)
	}
	if net.ParseIP(u.Hostname()) != nil {
		return "", "", fmt.Errorf("TCP tunnels need a proxy reached by host name: they use the host tunnel.<proxy host>, and the proxy URL %s has an IP address; the HTTP port-forward (without --tcp) still works", proxyURL)
	}
	host := "tunnel." + u.Hostname()
	if u.Port() != "" {
		host = net.JoinHostPort(host, u.Port())
	}
	return u.Scheme, host, nil
}

func wsScheme(scheme string) string {
	if scheme == "http" {
		return "ws"
	}
	return "wss"
}

// tcpListenAddresses returns the addresses to listen on: both loopback addresses by default.
// Another address requires allowRemote: it lets other hosts use the service with the user's
// identity.
func tcpListenAddresses(address string, allowRemote bool) ([]string, error) {
	switch address {
	case "", "localhost", "127.0.0.1":
		return utils.LoopbackAddresses, nil
	}
	ip := net.ParseIP(address)
	if ip == nil {
		return nil, fmt.Errorf("invalid address %q: use an IP address or localhost", address)
	}
	if !ip.IsLoopback() && !allowRemote {
		return nil, fmt.Errorf("listening on %s lets other hosts use the service with your credentials: add --allow-remote-bind to do it anyway", address)
	}
	return []string{address}, nil
}

// sessionEnd returns when a tunnel opened with token ends: at the token's expiry (exp), or at
// stored when the token carries none; zero when unknown.
func sessionEnd(token string, stored time.Time) time.Time {
	if parts := strings.Split(token, "."); len(parts) == 3 {
		if b, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil {
			var claims struct {
				Exp float64 `json:"exp"`
			}
			if json.Unmarshal(b, &claims) == nil && claims.Exp > 0 {
				return time.Unix(int64(claims.Exp), 0)
			}
		}
	}
	return stored
}

// describeEnd tells when a session ends, for the line printed when its tunnel opens.
func describeEnd(end time.Time) string {
	if end.IsZero() {
		return ""
	}
	end = end.Local()
	format := "15:04"
	if y, m, d := end.Date(); y != time.Now().Year() || m != time.Now().Month() || d != time.Now().Day() {
		format = "Jan 2 15:04"
	}
	return fmt.Sprintf(", session ends at %s (in %s)", end.Format(format), roundLeft(time.Until(end)))
}

// roundLeft writes a time left to the minute: 1h5m, or "less than a minute".
func roundLeft(left time.Duration) string {
	if left < time.Minute {
		return "less than a minute"
	}
	return strings.TrimSuffix(left.Round(time.Minute).String(), "0s")
}

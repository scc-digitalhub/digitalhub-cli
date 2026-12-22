// Package portforward is what `dhcli port-forward <entity>` does for any entity exposing a
// service (runs): listen locally and forward every request to the service, through the proxy of
// the environment, with the user's credentials.
package portforward

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/http/httputil"
	"net/url"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"dhcli/environment"
	"dhcli/handlers/utils"
)

const (
	cacheRefreshInterval = 2 * time.Minute
)

// debugTransport wraps an http.Transport with debug logging
type debugTransport struct {
	transport *http.Transport
	logger    *utils.StepLogger
}

func (dt *debugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	dt.logger.Debug(fmt.Sprintf("✈️ [Port-Forward] %s %s", req.Method, req.URL.String()))
	dt.logger.Debug(fmt.Sprintf("   Headers: %v", req.Header))

	// Add trace to log connection events
	trace := &httptrace.ClientTrace{
		ConnectStart: func(network, addr string) {
			dt.logger.Debug(fmt.Sprintf("   Connecting to %s (%s)", addr, network))
		},
		ConnectDone: func(network, addr string, err error) {
			if err != nil {
				dt.logger.Debug(fmt.Sprintf("   Connection failed: %v", err))
			} else {
				dt.logger.Debug(fmt.Sprintf("   Connected to %s", addr))
			}
		},
		GotFirstResponseByte: func() {
			dt.logger.Debug("   Received first response byte")
		},
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	resp, err := dt.transport.RoundTrip(req)
	if err != nil {
		dt.logger.Debug(fmt.Sprintf("   ❌ Error: %v", err))
		return resp, err
	}

	dt.logger.Debug(fmt.Sprintf("   Response: %d %s", resp.StatusCode, resp.Status))
	dt.logger.Debug(fmt.Sprintf("   Response Headers: %v", resp.Header))

	return resp, nil
}

func (dt *debugTransport) CloseIdleConnections() {
	dt.transport.CloseIdleConnections()
}

// ServiceInfo holds the resolved run information
type ServiceInfo struct {
	BaseURL   string
	FetchedAt time.Time
	Host      string
}

// portForwardTargetKey is the context key used to pass pre-computed target
// information from the outer handler into the ReverseProxy Rewrite hook.
type portForwardTargetKey struct{}

// portForwardTarget holds per-request target information derived from the
// current ServiceInfo, pre-computed before the ReverseProxy takes over.
type portForwardTarget struct {
	host  string // hostname[:port] of the service (for X-Proxy-Host)
	token string // access token valid when the request was accepted
}

// StartPortForward starts a local HTTP port-forward on the given port that
// tunnels traffic to the remote service resolved from the run resource.
// Authorization and routing headers are injected automatically.
// HTTP upgrades (WebSocket) are transparently tunneled.
// It listens on address (an IP address or localhost; callers default to the
// loopback address). If localPort is 0, a random port is assigned.
// Options are the flags every port-forward command takes.
type Options struct {
	Project string
	// Name selects the latest serving run with that name, instead of an id.
	Name string
	// Function selects the latest serving run of that function, instead of an id.
	Function string
	// Address is the local address to listen on: loopback by default. Any other address lets
	// other hosts use the service with the user's credentials.
	Address string
	// Port is the local port; 0 picks one.
	Port int
	// TCP is the service port to forward raw TCP to, over tunnels (RunTCP); 0 forwards HTTP (Run).
	TCP int
	// AllowRemoteBind allows a TCP forward to listen on an address other than loopback.
	AllowRemoteBind bool
	// Stdio carries stdin and stdout over one TCP tunnel instead of listening, for SSH's
	// ProxyCommand.
	Stdio bool
}

// Resolver returns the URL of the service to forward to; it is called again every
// cacheRefreshInterval, as the service may move.
type Resolver func(ctx context.Context) (string, error)

// Run forwards a local port to the service resolve returns, until ctx is done.
func Run(ctx context.Context, env *environment.Env, resolve Resolver, o Options) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	logger := utils.GetGlobalLogger()
	address := o.Address
	if address == "" {
		address = "127.0.0.1"
	}
	if address != "localhost" && net.ParseIP(address) == nil {
		return fmt.Errorf("invalid address %q: use an IP address or localhost", address)
	}
	if o.Port < 0 || o.Port > 65535 {
		return fmt.Errorf("invalid local port %d", o.Port)
	}
	localPort := o.Port

	proxyURLStr := env.ProxyURL()
	if proxyURLStr == "" {
		return fmt.Errorf("the environment has no proxy configured")
	}

	proxyURL, err := url.Parse(proxyURLStr)
	if err != nil {
		return fmt.Errorf("invalid proxy URL: %w", err)
	}

	logger.Step(fmt.Sprintf("Using proxy %s", proxyURL.String()))

	// Resolved host header value for the remote proxy (constant for lifetime)
	proxyHost := proxyURL.Hostname()
	if proxyURL.Port() != "" {
		proxyHost = proxyURL.Hostname() + ":" + proxyURL.Port()
	}

	// ServiceInfo cache and token source, guarded by mu. The lock also
	// serializes every Viper access made while serving (Viper is not
	// goroutine-safe and a token refresh writes to it).
	service := &ServiceInfo{}
	tokens := environment.NewTokenSource()
	var mu sync.Mutex

	// Renew the access token up front if it is missing or about to expire
	if _, err := tokens.Token(); err != nil {
		return fmt.Errorf("authorization token not available: %w", err)
	}

	if err := refreshServiceInfo(ctx, service, resolve); err != nil {
		return err
	}

	transport := &http.Transport{
		// IMPORTANT for streaming / SSE
		DisableCompression:    true,
		ForceAttemptHTTP2:     false,
		ResponseHeaderTimeout: 0,
	}

	var httpTransport http.RoundTripper = transport

	// Wrap with debug transport if in verbose mode
	if logger.IsVerbose() {
		httpTransport = &debugTransport{
			transport: transport,
			logger:    logger,
		}
	}

	// ReverseProxy performs the actual forwarding, including HTTP Upgrade
	// (WebSocket) tunneling when the upstream responds with 101.
	rp := &httputil.ReverseProxy{
		// Rewrite is called by ReverseProxy for every request (including
		// WebSocket upgrades). It sets the outbound URL and injects the
		// required headers. Target information was pre-computed by the outer
		// handler and stored in the request context.
		Rewrite: func(pr *httputil.ProxyRequest) {
			target := pr.In.Context().Value(portForwardTargetKey{}).(portForwardTarget)

			// Plain mapping: the local root is the service root, so the
			// path and query are forwarded as received.
			pr.Out.URL.Scheme = proxyURL.Scheme
			pr.Out.URL.Host = proxyHost

			// Rewrite the Host header so the remote proxy routes correctly
			pr.Out.Host = proxyHost

			// Tell the remote proxy which backend service to reach
			pr.Out.Header.Set("X-Proxy-Host", target.host)

			// Declare the local origin the user is browsing, so the service
			// builds absolute URLs and redirects that point back to this
			// port-forward (http://localhost:<port>). The proxy accepts it only
			// as a loopback origin; otherwise the service sees its public
			// proxy address. X-Proxy-Forwarded-Host is the proxy's own header
			// and takes priority (front ends may overwrite X-Forwarded-Host).
			pr.Out.Header.Set("X-Proxy-Forwarded-Host", pr.In.Host)
			pr.Out.Header.Set("X-Forwarded-Host", pr.In.Host)
			pr.Out.Header.Set("X-Forwarded-Proto", "http")

			// Authenticate with the remote proxy
			pr.Out.Header.Set("Authorization", fmt.Sprintf("Bearer %s", target.token))
		},
		Transport: httpTransport,
		// FlushInterval -1 means flush immediately after each write, which is
		// required for streaming responses (SSE, chunked transfer, etc.).
		FlushInterval: -1,
	}

	// Outer handler: refresh ServiceInfo cache if stale (returning a proper
	// HTTP error on failure), then hand off to ReverseProxy.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		// Renew the access token ahead of its expiry. The request is sent
		// once with the token valid at this point and never retried.
		authToken, err := tokens.Token()
		if err != nil {
			mu.Unlock()
			http.Error(w, fmt.Sprintf("Failed to refresh access token: %v", err), 502)
			return
		}
		if time.Since(service.FetchedAt) > cacheRefreshInterval {
			if err := refreshServiceInfo(r.Context(), service, resolve); err != nil {
				mu.Unlock()
				http.Error(w, fmt.Sprintf("Failed to refresh run info: %v", err), 502)
				return
			}
		}
		svcInfo := *service // copy under lock
		mu.Unlock()

		target := portForwardTarget{
			host:  svcInfo.Host,
			token: authToken,
		}
		r = r.WithContext(context.WithValue(r.Context(), portForwardTargetKey{}, target))
		rp.ServeHTTP(w, r)
	})

	server := &http.Server{
		Handler:      handler,
		ReadTimeout:  0,
		WriteTimeout: 0,
		IdleTimeout:  0,
		BaseContext: func(l net.Listener) context.Context {
			return ctx
		},
	}

	// Listen on the given address; port 0 picks a random port
	addr := net.JoinHostPort(address, strconv.Itoa(localPort))

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	listenAddr := ln.Addr().(*net.TCPAddr)
	port := listenAddr.Port
	logger.Success(fmt.Sprintf("Port-forward listening on %s", listenAddr.String()))
	logger.Info(fmt.Sprintf("Forwarding to %s", service.BaseURL))
	if listenAddr.IP.IsLoopback() {
		// The local root is the service root: a path in the service URL is
		// not added to requests, so clients include it themselves.
		localURL := fmt.Sprintf("http://localhost:%d", port)
		if u, err := url.Parse(service.BaseURL); err == nil {
			localURL += strings.TrimSuffix(u.Path, "/")
		}
		logger.Info(fmt.Sprintf("Configure clients to use %s", localURL))
	} else {
		logger.Warn(fmt.Sprintf("Listening on %s: other hosts that can reach this address use the service with your credentials", address))
	}

	// Handle context cancellation
	go func() {
		<-ctx.Done()
		logger.Info("Shutting down port-forward...")
		server.Shutdown(context.Background())
	}()

	if err := server.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// refreshServiceInfo fetches the run resource and extracts the baseURL
// refreshServiceInfo resolves the service URL into service.
func refreshServiceInfo(ctx context.Context, service *ServiceInfo, resolve Resolver) error {
	baseURL, err := resolve(ctx)
	if err != nil {
		return err
	}
	// a service URL without a scheme is plain http
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return fmt.Errorf("invalid service URL %q: %w", baseURL, err)
	}
	service.BaseURL = baseURL
	service.Host = parsedURL.Host
	service.FetchedAt = time.Now()
	utils.GetGlobalLogger().Debug(fmt.Sprintf("Service URL resolved to %s (host %s)", baseURL, service.Host))
	return nil
}

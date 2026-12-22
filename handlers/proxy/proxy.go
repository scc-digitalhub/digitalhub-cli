// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package proxy is what `dhcli proxy <entity>` does for any entity exposing a service (runs):
// open the browser on the service, authenticated with the proxy of the environment.
package proxy

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"dhcli/environment"
	"dhcli/handlers/utils"
)

//go:embed proxy_page.html
var proxyPageFS embed.FS

const browserProxyTimeout = 2 * time.Minute

// proxyPageData holds the template data for the authentication bootstrap page.
type proxyPageData struct {
	AuthEndpoint string
	Token        string
	ServiceURL   string
}

// StartBrowserProxy bootstraps an authenticated browser session to a remote
// service. It starts a temporary localhost HTTP server, serves a single
// auto-submitting HTML form, and opens the browser. The form POSTs credentials
// to the remote proxy's /auth endpoint, which sets a session cookie and
// redirects the browser directly to the service. The local server shuts down
// once the page has been delivered or after a timeout.
//
// Unlike port-forward, the CLI does NOT proxy any HTTP traffic. After the
// initial bootstrap the browser communicates directly with the remote proxy.
// Options are the flags every proxy command takes.
type Options struct {
	Project string
	// Name selects the latest serving run with that name, instead of an id.
	Name string
	// Function selects the latest serving run of that function, instead of an id.
	Function string
}

// Resolver returns the URL of the service to open.
type Resolver func(ctx context.Context) (string, error)

// Run serves, once and on loopback only, a page that posts the user's token to the proxy's /auth
// endpoint and moves on to the service, opens the browser on it, and returns when the page is
// served or ctx is done. No traffic goes through dhcli afterwards.
func Run(ctx context.Context, env *environment.Env, resolve Resolver) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	logger := utils.GetGlobalLogger()

	proxyURLStr := env.ProxyURL()
	if proxyURLStr == "" {
		return fmt.Errorf("the environment has no proxy configured")
	}
	authToken, err := environment.NewTokenSource().Token()
	if err != nil {
		return fmt.Errorf("authorization token not available: %w", err)
	}

	logger.Step("Resolving service URL...")
	serviceURL, err := resolve(ctx)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(serviceURL, "http://") && !strings.HasPrefix(serviceURL, "https://") {
		serviceURL = "http://" + serviceURL
	}

	authEndpoint := strings.TrimSuffix(proxyURLStr, "/") + "/auth"

	logger.Step("Authenticating browser...")
	localURL, doneCh, stop, err := startBrowserProxyServer(ctx, authEndpoint, authToken, serviceURL)
	if err != nil {
		return fmt.Errorf("failed to start local server: %w", err)
	}
	defer stop()

	logger.Step("Opening browser...")
	if err := utils.OpenBrowser(localURL); err != nil {
		logger.Error(fmt.Sprintf("failed to open browser: %v", err))
		logger.Info(fmt.Sprintf("Open manually: %s", localURL))
	}

	logger.Info("Waiting for browser connection...")

	select {
	case <-doneCh:
		// page was served; browser is now navigating to the remote service
	case <-ctx.Done():
		// cancelled by signal or parent context
	}

	return nil
}

// startBrowserProxyServer starts a temporary localhost HTTP server that serves
// the authentication bootstrap page. It returns the local URL to open, a done
// channel that is closed once the page has been served (or the timeout fires),
// a stop function, and any startup error.
func startBrowserProxyServer(
	ctx context.Context,
	authEndpoint string,
	authToken string,
	serviceBaseURL string,
) (localURL string, doneCh <-chan struct{}, stop func(), err error) {
	logger := utils.GetGlobalLogger()

	ctx, cancel := context.WithTimeout(ctx, browserProxyTimeout)

	tmpl, tmplErr := template.ParseFS(proxyPageFS, "proxy_page.html")
	if tmplErr != nil {
		cancel()
		return "", nil, nil, fmt.Errorf("failed to parse proxy page template: %w", tmplErr)
	}

	mux := http.NewServeMux()
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		ReadTimeout:       15 * time.Second,
	}

	// Loopback only: the page carries the user's token. The page is opened as localhost, the
	// loopback origin proxies accept at /auth, on both addresses localhost may resolve to.
	listeners, listenErr := utils.ListenSamePort(utils.LoopbackAddresses, 0)
	if listenErr != nil {
		cancel()
		return "", nil, nil, fmt.Errorf("failed to bind local port: %w", listenErr)
	}

	// The page answers at a random path only: another local program that finds the port cannot
	// fetch the token by asking for /. The path is not part of the origin the proxy checks.
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		cancel()
		for _, ln := range listeners {
			ln.Close()
		}
		return "", nil, nil, err
	}
	pagePath := "/" + base64.RawURLEncoding.EncodeToString(secret) + "/"
	port := listeners[0].Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://localhost:%d%s", port, pagePath)

	done := make(chan struct{})
	doneOnce := sync.Once{}
	closeDone := func() { doneOnce.Do(func() { close(done) }) }

	stopOnce := sync.Once{}
	stopFn := func() {
		stopOnce.Do(func() {
			cancel()
			closeDone()
			shutdownCtx, c := context.WithTimeout(context.Background(), 3*time.Second)
			defer c()
			_ = srv.Shutdown(shutdownCtx)
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != pagePath {
			http.NotFound(w, r) // not the page: the server keeps waiting for the browser
			return
		}
		// Ignore requests that arrive after shutdown has been initiated
		select {
		case <-ctx.Done():
			http.Error(w, "gone", http.StatusGone)
			return
		default:
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		data := proxyPageData{
			AuthEndpoint: authEndpoint,
			Token:        authToken,
			ServiceURL:   serviceBaseURL,
		}

		if execErr := tmpl.Execute(w, data); execErr != nil {
			logger.Error(fmt.Sprintf("proxy page template error: %v", execErr))
		}

		logger.Info("Authentication page served.")

		// Shut down after delivering the page. Use a goroutine so the HTTP
		// response is fully flushed before the server is closed.
		go stopFn()
	})

	for _, ln := range listeners {
		go func() { _ = srv.Serve(ln) }()
	}

	// Auto-stop when the timeout fires
	go func() {
		<-ctx.Done()
		stopFn()
	}()

	return url, done, stopFn, nil
}

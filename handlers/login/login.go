// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
// SPDX-License-Identifier: Apache-2.0

// Package login is `dhcli login`: authenticate with the environment, in the browser (OAuth2
// authorization code with PKCE), with a personal access token, or with a username and password.
package login

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/spf13/viper"

	"dhcli/handlers/utils"
	"dhcli/keys"
)

//go:embed callback.html
var callbackFS embed.FS

type OAuthResult struct {
	TokenJSON   []byte
	RedirectURI string
	Err         error
}

var logger = utils.GetGlobalLogger()

// openBrowser opens the authorization URL. Tests replace it.
var openBrowser = utils.OpenBrowser

// loginTimeout bounds the wait for the browser to come back to the CLI.
var loginTimeout = 180 * time.Second

// ==========================
// BROWSER FLOW
// ==========================

// Run logs in in the browser: OAuth2 authorization code with PKCE. It prints the authorization URL
// to out and waits for Enter on in before opening the browser.
func Run(in io.Reader, out io.Writer) error {
	if err := utils.CheckEndpoint(); err != nil {
		return err
	}
	utils.CheckUpdateEnvironment()
	if err := utils.CheckApiLevel(keys.ApiLevelKey, keys.LoginMin, keys.LoginMax); err != nil {
		return err
	}

	verifier, challenge := generatePKCE()
	state := randomString(32)

	ctx := context.Background()

	redirectURI, resultCh, stop, err := startAuthCodeServer(ctx, verifier, state, loginTimeout)
	if err != nil {
		return fmt.Errorf("impossibile avviare il server locale: %w", err)
	}
	defer stop()

	authURL, err := buildAuthURL(challenge, state, redirectURI)
	if err != nil {
		return err
	}

	fmt.Fprintln(out, "────────────────────────────────────────────────────────────")
	fmt.Fprintln(out, "  The following URL will be opened in your browser:        ")
	fmt.Fprintln(out, "────────────────────────────────────────────────────────────")
	fmt.Fprintln(out, authURL)
	fmt.Fprintln(out, "────────────────────────────────────────────────────────────")
	fmt.Fprint(out, "Press Enter to continue... ")

	_, _ = bufio.NewReader(in).ReadBytes('\n')

	if err := openBrowser(authURL); err != nil {
		logger.Error(fmt.Sprintf("browser open error: %v", err))
	}

	// The channel is closed without a result when the wait times out.
	res, ok := <-resultCh
	if !ok {
		return fmt.Errorf("login timed out after %s: the browser did not come back", loginTimeout)
	}
	if res.Err != nil {
		return res.Err
	}

	if err := storeTokens(res.TokenJSON); err != nil {
		return err
	}

	logger.Success("Login successful")
	return nil
}

// ==========================
// PAT (NON-INTERACTIVE) FLOW
// ==========================

// RunPAT performs an OAuth2 token exchange (RFC 8693) using a Personal
// Access Token as the subject token. This is suitable for non-interactive
// environments such as CI jobs or containers.
func RunPAT(pat string) error {
	if err := utils.CheckEndpoint(); err != nil {
		return err
	}
	utils.CheckUpdateEnvironment()
	if err := utils.CheckApiLevel(keys.ApiLevelKey, keys.LoginMin, keys.LoginMax); err != nil {
		return err
	}

	scopes := discoveredScopes()
	if len(scopes) == 0 {
		scopes = []string{"openid", "profile"}
	}

	body, err := requestToken(url.Values{
		"grant_type":           {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token":        {pat},
		"subject_token_type":   {"urn:ietf:params:oauth:token-type:pat"},
		"requested_token_type": {"urn:ietf:params:oauth:token-type:access_token"},
		"scope":                {strings.Join(scopes, " ")},
	})
	if err != nil {
		return fmt.Errorf("token exchange: %w", err)
	}
	if err := storeTokens(body); err != nil {
		return err
	}

	logger.Success("Login successful (PAT token exchange)")
	return nil
}

// ==========================
// PASSWORD (NON-INTERACTIVE) FLOW
// ==========================

// passwordGrant is the OAuth2 resource owner password grant type.
const passwordGrant = "password"

// RunPassword logs in with the username and password of a basic user of the environment, with
// the OAuth2 password grant. It always asks for a refresh token and the credentials, as the other
// logins get them. The password is sent once and never stored.
func RunPassword(username, password string) error {
	if err := utils.CheckEndpoint(); err != nil {
		return err
	}
	utils.CheckUpdateEnvironment()
	if err := utils.CheckApiLevel(keys.ApiLevelKey, keys.LoginMin, keys.LoginMax); err != nil {
		return err
	}

	// An environment that lists its grants and not this one has basic users disabled. One that
	// lists none was registered before the list was kept: let the token endpoint answer.
	if grants := splitList(viper.GetString(keys.OAuth2GrantTypesSupported)); len(grants) > 0 && !slices.Contains(grants, passwordGrant) {
		return fmt.Errorf("password login is not enabled on this environment")
	}

	scopes := withScopes(discoveredScopes(), "openid", "credentials", "offline_access")
	body, err := requestToken(url.Values{
		"grant_type": {passwordGrant},
		"username":   {username},
		"password":   {password},
		"scope":      {strings.Join(scopes, " ")},
	})
	if err != nil {
		return fmt.Errorf("password login: %w", err)
	}
	if err := storeTokens(body); err != nil {
		return err
	}

	var res utils.Oauth2TokenResponse
	if json.Unmarshal(body, &res) == nil && res.RefreshToken == "" {
		logger.Warn("No refresh token issued: log in again when the access token expires")
	}

	logger.Success("Login successful (password)")
	return nil
}

// ==========================
// TOKEN ENDPOINT
// ==========================

// requestToken posts form, with the environment's client id, to its token endpoint and returns
// the response body.
func requestToken(form url.Values) ([]byte, error) {
	if missing := utils.EnsureEnvironmentKeys(keys.OAuth2TokenEndpoint, keys.DhCoreClientId); len(missing) > 0 {
		return nil, fmt.Errorf("%s not configured by the environment", strings.Join(missing, ", "))
	}
	tokenURL := viper.GetString(keys.OAuth2TokenEndpoint)
	form.Set("client_id", viper.GetString(keys.DhCoreClientId))

	client := utils.GetDebugHTTPClient()
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	resp, err := client.PostForm(tokenURL, form)
	if err != nil {
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint answered %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// storeTokens keeps the tokens and credentials of a token response, in Viper and in the ini file.
func storeTokens(body []byte) error {
	credKeys, err := utils.ApplyTokenResponse(body)
	if err != nil {
		return fmt.Errorf("failed to apply token response: %w", err)
	}
	credKeys = append(credKeys, keys.CredentialsList)
	if err := utils.PersistCurrentEnv(credKeys); err != nil {
		return fmt.Errorf("logged in, but the credentials could not be saved: %w", err)
	}
	return nil
}

// discoveredScopes returns the scopes the environment supports, as discovered.
func discoveredScopes() []string {
	return splitList(viper.GetString(keys.OAuth2ScopesSupported))
}

// withScopes returns scopes with every scope of required it lacks appended.
func withScopes(scopes []string, required ...string) []string {
	out := slices.Clone(scopes)
	for _, r := range required {
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// splitList splits a list of values separated by commas or white space.
func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t'
	})
}

// ==========================
// PKCE
// ==========================
func generatePKCE() (verifier, challenge string) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"

	verifier = randomStringCharset(64, charset)

	h := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h[:])

	return
}

func randomString(n int) string {
	return randomStringCharset(n, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789")
}

func randomStringCharset(n int, charset string) string {
	b := make([]byte, n)
	for i := range b {
		_, _ = rand.Read(b[i : i+1])
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}

// ==========================
// OAUTH SERVER CORE
// ==========================
func startAuthCodeServer(
	ctx context.Context,
	verifier string,
	state string,
	timeout time.Duration,
) (string, <-chan OAuthResult, func(), error) {

	out := make(chan OAuthResult, 1)

	ctx, cancel := context.WithTimeout(ctx, timeout)

	mux := http.NewServeMux()

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		ReadTimeout:       15 * time.Second,
	}

	// -------------------------
	// PORT BINDING
	// -------------------------
	// Loopback only, on both addresses localhost may resolve to: the redirect URI names
	// localhost, and the browser may pick either. Other hosts cannot reach the callback.
	listeners, err := utils.ListenSamePort(utils.LoopbackAddresses, 0)
	if err != nil {
		cancel()
		return "", nil, nil, fmt.Errorf("failed to bind local port: %w", err)
	}

	port := listeners[0].Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://localhost:%d/callback", port)

	// -------------------------
	// CLEAN STOP FUNCTION
	// -------------------------
	stopOnce := sync.Once{}
	stop := func() {
		stopOnce.Do(func() {
			cancel()

			shutdownCtx, cancel2 := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel2()

			_ = srv.Shutdown(shutdownCtx)
			close(out)
		})
	}

	// -------------------------
	// CALLBACK HANDLER
	// -------------------------
	// The handler stops the server in a goroutine: Shutdown waits for the handler to return.
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {

		// avoid late execution after timeout
		select {
		case <-ctx.Done():
			return
		default:
		}

		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			select {
			case out <- OAuthResult{Err: fmt.Errorf("state mismatch")}:
			default:
			}
			go stop()
			return
		}

		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}

		token, err := exchangeAuthCode(verifier, redirectURI, code)
		if err != nil {
			http.Error(w, "token exchange failed", http.StatusInternalServerError)
			select {
			case out <- OAuthResult{Err: fmt.Errorf("token exchange failed: %w", err)}:
			default:
			}
			go stop()
			return
		}

		w.Header().Set("Content-Type", "text/html")

		tmpl, err := template.ParseFS(callbackFS, "callback.html")
		if err != nil {
			http.Error(w, fmt.Sprintf("Template error: %v", err), http.StatusInternalServerError)
			return
		}

		var prettyJSON bytes.Buffer
		if err := json.Indent(&prettyJSON, token, "", "  "); err != nil {
			prettyJSON.Write(token)
		}

		data := map[string]string{
			"TokenData": prettyJSON.String(),
		}

		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("template execute error: %v", err)
		}
		select {
		case out <- OAuthResult{
			TokenJSON:   token,
			RedirectURI: redirectURI,
		}:
		default:
		}

		go stop()
	})

	// -------------------------
	// SERVER START (race-safe)
	// -------------------------
	for _, ln := range listeners {
		go func() { _ = srv.Serve(ln) }()
	}

	// auto-stop on timeout
	go func() {
		<-ctx.Done()
		stop()
	}()

	return redirectURI, out, stop, nil
}

// ==========================
// TOKEN EXCHANGE
// ==========================
func exchangeAuthCode(verifier, redirectURI, code string) ([]byte, error) {
	return requestToken(url.Values{
		"grant_type":    {"authorization_code"},
		"code_verifier": {verifier},
		"code":          {code},
		"redirect_uri":  {redirectURI},
	})
}

// ==========================
// AUTH URL BUILDER
// ==========================
func buildAuthURL(chal, state, redirectURI string) (string, error) {
	if missing := utils.EnsureEnvironmentKeys(keys.OAuth2AuthorizationEndpoint, keys.DhCoreClientId); len(missing) > 0 {
		return "", fmt.Errorf("%s not configured by the environment", strings.Join(missing, ", "))
	}
	scope := strings.Join(discoveredScopes(), " ")

	v := url.Values{
		"response_type":         {"code"},
		"client_id":             {viper.GetString(keys.DhCoreClientId)},
		"redirect_uri":          {redirectURI},
		"code_challenge":        {chal},
		"code_challenge_method": {"S256"},
		"state":                 {state},
	}

	base := viper.GetString(keys.OAuth2AuthorizationEndpoint)

	return base + "?" + v.Encode() + "&scope=" + url.QueryEscape(scope), nil
}

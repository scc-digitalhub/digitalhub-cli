// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package login

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dhcli/handlers/utils"
	"dhcli/internal/corestub"

	"github.com/spf13/viper"
	"gopkg.in/ini.v1"
)

// environment writes an ini file for an environment whose token and authorization endpoints are
// on stub, loads it as dhcli does and returns its path. The token endpoint answers status and
// body.
func environment(t *testing.T, status int, body string) (*corestub.Server, string) {
	t.Helper()
	stub := corestub.New(t)
	stub.Handle("POST", "/auth/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})

	content := fmt.Sprintf(`[DEFAULT]
current_environment = test

[test]
dhcore_endpoint = %[1]s
dhcore_api_level = 10
updated_environment = %[2]s
dhcore_client_id = cli
oauth2_token_endpoint = %[1]s/auth/token
oauth2_authorization_endpoint = %[1]s/auth/authorize
oauth2_scopes_supported = openid,profile,credentials,offline_access
`, stub.URL, time.Now().UTC().Format(time.RFC3339))
	path := filepath.Join(t.TempDir(), "config.ini")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DH_CONFIG", path)
	viper.Reset()
	t.Cleanup(viper.Reset)
	if err := utils.RegisterIniCfgWithViper(""); err != nil {
		t.Fatal(err)
	}
	return stub, path
}

// browser stands in for the user's browser: it follows the authorization URL back to the
// callback of the CLI with the query answer returns.
type browser struct {
	authURL *url.URL
	status  int // of the callback page
}

func useBrowser(t *testing.T, answer func(auth url.Values) url.Values) *browser {
	t.Helper()
	b := &browser{}
	prev := openBrowser
	t.Cleanup(func() { openBrowser = prev })
	openBrowser = func(u string) error {
		parsed, err := url.Parse(u)
		if err != nil {
			t.Fatal(err)
		}
		b.authURL = parsed
		resp, err := http.Get(parsed.Query().Get("redirect_uri") + "?" + answer(parsed.Query()).Encode())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		b.status = resp.StatusCode
		return nil
	}
	return b
}

// approve answers as the authorization server does when the user logs in.
func approve(auth url.Values) url.Values {
	return url.Values{"state": {auth.Get("state")}, "code": {"c1"}}
}

func TestBrowserLogin(t *testing.T) {
	stub, path := environment(t, http.StatusOK, `{"access_token":"at","refresh_token":"rt","expires_in":3600,"aws_access_key_id":"ak"}`)
	b := useBrowser(t, approve)

	var out bytes.Buffer
	start := time.Now()
	if err := Run(strings.NewReader("\n"), &out); err != nil {
		t.Fatalf("login: %v", err)
	}
	// The callback page must not wait for the shutdown of the server that serves it.
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("login took %s", d)
	}

	auth := b.authURL.Query()
	if got := b.authURL.Scheme + "://" + b.authURL.Host + b.authURL.Path; got != stub.URL+"/auth/authorize" {
		t.Errorf("authorization endpoint %s", got)
	}
	for k, want := range map[string]string{
		"response_type":         "code",
		"client_id":             "cli",
		"code_challenge_method": "S256",
		"scope":                 "openid profile credentials offline_access",
	} {
		if got := auth.Get(k); got != want {
			t.Errorf("authorization %s = %q, want %q", k, got, want)
		}
	}
	if !strings.Contains(out.String(), b.authURL.String()) {
		t.Errorf("the authorization URL was not printed:\n%s", out.String())
	}
	if b.status != http.StatusOK {
		t.Errorf("callback page status %d", b.status)
	}

	form, err := url.ParseQuery(stub.Last("POST").Body)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"grant_type":   "authorization_code",
		"client_id":    "cli",
		"code":         "c1",
		"redirect_uri": auth.Get("redirect_uri"),
	} {
		if got := form.Get(k); got != want {
			t.Errorf("token %s = %q, want %q", k, got, want)
		}
	}
	sum := sha256.Sum256([]byte(form.Get("code_verifier")))
	if base64.RawURLEncoding.EncodeToString(sum[:]) != auth.Get("code_challenge") {
		t.Error("the code verifier does not match the code challenge")
	}

	cfg, err := ini.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	sec := cfg.Section("test")
	for k, want := range map[string]string{"dhcore_access_token": "at", "dhcore_refresh_token": "rt", "aws_access_key_id": "ak"} {
		if got := sec.Key(k).String(); got != want {
			t.Errorf("ini %s = %q, want %q", k, got, want)
		}
	}
}

func TestBrowserLoginStateMismatch(t *testing.T) {
	stub, _ := environment(t, http.StatusOK, `{"access_token":"at"}`)
	b := useBrowser(t, func(url.Values) url.Values {
		return url.Values{"state": {"forged"}, "code": {"c1"}}
	})

	if err := Run(strings.NewReader("\n"), io.Discard); err == nil || !strings.Contains(err.Error(), "state mismatch") {
		t.Fatalf("got error %v, want a state mismatch", err)
	}
	if b.status != http.StatusBadRequest {
		t.Errorf("callback page status %d", b.status)
	}
	if stub.Last("POST").Path != "" {
		t.Error("the code was exchanged")
	}
}

func TestBrowserLoginTokenRejected(t *testing.T) {
	_, _ = environment(t, http.StatusBadRequest, `{"error":"invalid_grant"}`)
	b := useBrowser(t, approve)

	if err := Run(strings.NewReader("\n"), io.Discard); err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("got error %v, want one with the status", err)
	}
	if b.status != http.StatusInternalServerError {
		t.Errorf("callback page status %d", b.status)
	}
	if got := viper.GetString("dhcore_access_token"); got != "" {
		t.Errorf("access token %q after a failed login", got)
	}
}

func TestBrowserLoginTimeout(t *testing.T) {
	_, _ = environment(t, http.StatusOK, `{"access_token":"at"}`)
	prev := openBrowser
	t.Cleanup(func() { openBrowser = prev })
	openBrowser = func(string) error { return nil } // the user never logs in
	prevTimeout := loginTimeout
	t.Cleanup(func() { loginTimeout = prevTimeout })
	loginTimeout = 100 * time.Millisecond

	if err := Run(strings.NewReader("\n"), io.Discard); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("got error %v, want a timeout", err)
	}
}

// A config fetched before Core published its client id is refreshed when a login needs it, even
// when it is not yet outdated.
func TestPasswordLoginRefreshesMissingClientID(t *testing.T) {
	stub, path := environment(t, http.StatusOK, `{"access_token":"at","refresh_token":"rt"}`)
	viper.Set("dhcore_client_id", "")
	stub.Handle("GET", "/.well-known/configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"dhcore_api_level":"10","dhcore_client_id":"cli"}`))
	})
	stub.Handle("GET", "/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"token_endpoint":%q,"grant_types_supported":["password"]}`, stub.URL+"/auth/token")
	})

	if err := RunPassword("admin", "secret"); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString("dhcore_access_token"); got != "at" {
		t.Errorf("access token %q", got)
	}
	cfg, err := ini.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Section("test").Key("dhcore_client_id").String(); got != "cli" {
		t.Errorf("persisted client id %q", got)
	}
}

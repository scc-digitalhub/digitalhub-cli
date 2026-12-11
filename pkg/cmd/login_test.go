// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"dhcli/internal/corestub"

	"gopkg.in/ini.v1"
)

// tokenResponse is what the stub's token endpoint answers: tokens and a credential of a provider.
const tokenResponse = `{"access_token":"at","refresh_token":"rt","token_type":"Bearer","expires_in":3600,"aws_access_key_id":"ak"}`

// loginIni configures the token endpoint of stub, with the password grant when password.
func loginIni(stub *corestub.Server, password bool) string {
	grants := "refresh_token,urn:ietf:params:oauth:grant-type:token-exchange"
	if password {
		grants += ",password"
	}
	return "dhcore_client_id = cli\n" +
		"oauth2_token_endpoint = " + stub.URL + "/auth/token\n" +
		"oauth2_scopes_supported = openid,profile\n" +
		"oauth2_grant_types_supported = " + grants + "\n"
}

// tokenEndpoint answers the token requests to stub with status and body.
func tokenEndpoint(stub *corestub.Server, status int, body string) {
	stub.Handle("POST", "/auth/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
}

// clearLoginEnv unsets the variables that choose a login, so the shell running the tests cannot.
func clearLoginEnv(t *testing.T) {
	for _, v := range []string{"DHCORE_PERSONAL_ACCESS_TOKEN", "DHCORE_PAT", "DHCORE_USER", "DHCORE_PASSWORD"} {
		t.Setenv(v, "")
	}
}

// tokenRequest returns the form of the last token request to stub, or nil if there was none.
func tokenRequest(t *testing.T, stub *corestub.Server) url.Values {
	t.Helper()
	req := stub.Last("POST")
	if req.Path != "/auth/token" {
		return nil
	}
	form, err := url.ParseQuery(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	return form
}

// checkStored fails unless the ini file at path holds the tokens and credential of tokenResponse.
func checkStored(t *testing.T, path string) {
	t.Helper()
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
	if sec.Key("dhcore_expires_at").String() == "" {
		t.Error("ini has no dhcore_expires_at")
	}
	if list := sec.Key("credentials_list").String(); !strings.Contains(list, "aws_access_key_id") {
		t.Errorf("credentials_list %q lacks aws_access_key_id", list)
	}
}

func TestLoginPasswordStdin(t *testing.T) {
	clearLoginEnv(t)
	stub := corestub.New(t)
	tokenEndpoint(stub, http.StatusOK, tokenResponse)

	out, path, err := dhcliWith(t, stub, setup{ini: loginIni(stub, true), stdin: "s3cret\n"}, "login", "-u", "alice", "--password-stdin")
	if err != nil {
		t.Fatalf("login: %v\n%s", err, out)
	}

	form := tokenRequest(t, stub)
	for k, want := range map[string]string{"grant_type": "password", "client_id": "cli", "username": "alice", "password": "s3cret"} {
		if got := form.Get(k); got != want {
			t.Errorf("form %s = %q, want %q", k, got, want)
		}
	}
	scopes := strings.Fields(form.Get("scope"))
	for _, s := range []string{"openid", "profile", "credentials", "offline_access"} {
		if !strings.Contains(" "+strings.Join(scopes, " ")+" ", " "+s+" ") {
			t.Errorf("scope %q lacks %s", form.Get("scope"), s)
		}
	}

	checkStored(t, path)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "s3cret") {
		t.Errorf("the password was stored:\n%s", raw)
	}
}

func TestLoginPasswordSources(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		args []string
		user string
	}{
		{"flag user, env password", map[string]string{"DHCORE_PASSWORD": "s3cret"}, []string{"-u", "alice"}, "alice"},
		{"env user and password", map[string]string{"DHCORE_USER": "bob", "DHCORE_PASSWORD": "s3cret"}, nil, "bob"},
		{"flag user wins over env user", map[string]string{"DHCORE_USER": "bob", "DHCORE_PASSWORD": "s3cret"}, []string{"-u", "alice"}, "alice"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clearLoginEnv(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			stub := corestub.New(t)
			tokenEndpoint(stub, http.StatusOK, tokenResponse)

			out, path, err := dhcliWith(t, stub, setup{ini: loginIni(stub, true)}, append([]string{"login"}, c.args...)...)
			if err != nil {
				t.Fatalf("login: %v\n%s", err, out)
			}
			form := tokenRequest(t, stub)
			if form.Get("grant_type") != "password" || form.Get("username") != c.user || form.Get("password") != "s3cret" {
				t.Errorf("form %v", form)
			}
			checkStored(t, path)
		})
	}
}

func TestLoginPasswordErrors(t *testing.T) {
	cases := []struct {
		name     string
		password bool // the environment lists the password grant
		status   int
		stdin    string
		args     []string
		want     string
		sent     bool // a token request is sent
	}{
		{"rejected", true, http.StatusBadRequest, "wrong", []string{"-u", "alice", "--password-stdin"}, "400", true},
		{"grant not enabled", false, http.StatusOK, "s3cret", []string{"-u", "alice", "--password-stdin"}, "not enabled", false},
		{"empty stdin", true, http.StatusOK, "\n", []string{"-u", "alice", "--password-stdin"}, "no password on standard input", false},
		{"no password, no terminal", true, http.StatusOK, "", []string{"-u", "alice"}, "--password-stdin", false},
		{"stdin without username", true, http.StatusOK, "s3cret", []string{"--password-stdin"}, "needs --username", false},
		{"pat and username", true, http.StatusOK, "", []string{"--pat", "p", "-u", "alice"}, "none of the others", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clearLoginEnv(t)
			stub := corestub.New(t)
			tokenEndpoint(stub, c.status, `{"error":"invalid_grant"}`)

			_, path, err := dhcliWith(t, stub, setup{ini: loginIni(stub, c.password), stdin: c.stdin}, append([]string{"login"}, c.args...)...)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got error %v, want one with %q", err, c.want)
			}
			if sent := tokenRequest(t, stub) != nil; sent != c.sent {
				t.Errorf("token request sent: %v, want %v", sent, c.sent)
			}
			cfg, err := ini.Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.Section("test").Key("dhcore_access_token").String(); got != "t" {
				t.Errorf("failed login changed the access token to %q", got)
			}
		})
	}
}

func TestLoginPAT(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		args []string
	}{
		{"flag", nil, []string{"--pat", "p1"}},
		{"DHCORE_PERSONAL_ACCESS_TOKEN", map[string]string{"DHCORE_PERSONAL_ACCESS_TOKEN": "p1"}, nil},
		{"DHCORE_PAT", map[string]string{"DHCORE_PAT": "p1"}, nil},
		{"env pat wins over env user", map[string]string{"DHCORE_PAT": "p1", "DHCORE_USER": "bob", "DHCORE_PASSWORD": "s3cret"}, nil},
		{"flag pat wins over env user", map[string]string{"DHCORE_USER": "bob", "DHCORE_PASSWORD": "s3cret"}, []string{"--pat", "p1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clearLoginEnv(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			stub := corestub.New(t)
			tokenEndpoint(stub, http.StatusOK, tokenResponse)

			out, path, err := dhcliWith(t, stub, setup{ini: loginIni(stub, true)}, append([]string{"login"}, c.args...)...)
			if err != nil {
				t.Fatalf("login: %v\n%s", err, out)
			}
			form := tokenRequest(t, stub)
			want := map[string]string{
				"grant_type":           "urn:ietf:params:oauth:grant-type:token-exchange",
				"client_id":            "cli",
				"subject_token":        "p1",
				"subject_token_type":   "urn:ietf:params:oauth:token-type:pat",
				"requested_token_type": "urn:ietf:params:oauth:token-type:access_token",
				"scope":                "openid profile",
			}
			for k, v := range want {
				if got := form.Get(k); got != v {
					t.Errorf("form %s = %q, want %q", k, got, v)
				}
			}
			checkStored(t, path)
		})
	}

	t.Run("rejected", func(t *testing.T) {
		clearLoginEnv(t)
		stub := corestub.New(t)
		tokenEndpoint(stub, http.StatusBadRequest, `{"error":"invalid_grant"}`)
		if _, _, err := dhcliWith(t, stub, setup{ini: loginIni(stub, true)}, "login", "--pat", "p1"); err == nil || !strings.Contains(err.Error(), "400") {
			t.Errorf("got error %v, want one with the status", err)
		}
	})
}

// TestLoginBrowserByDefault checks that with nothing to log in without a browser, login goes to
// the browser flow. The environment has no authorization endpoint, so it stops before opening
// the browser.
func TestLoginBrowserByDefault(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"nothing":   nil,
		"user only": {"DHCORE_USER": "bob"},
	} {
		t.Run(name, func(t *testing.T) {
			clearLoginEnv(t)
			for k, v := range env {
				t.Setenv(k, v)
			}
			stub := corestub.New(t)
			tokenEndpoint(stub, http.StatusOK, tokenResponse)

			_, _, err := dhcliWith(t, stub, setup{ini: loginIni(stub, true)}, "login")
			if err == nil || !strings.Contains(err.Error(), "authorization_endpoint") {
				t.Errorf("got error %v, want the browser flow's", err)
			}
			if tokenRequest(t, stub) != nil {
				t.Error("a token request was sent")
			}
		})
	}
}

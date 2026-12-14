// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dhcli/handlers/utils"
	"dhcli/internal/corestub"

	"github.com/spf13/viper"
)

// jwt returns an unsigned JWT issued at iat, named by sub so tests can tell tokens apart.
func jwt(sub string, iat time.Time) string {
	payload := base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, `{"sub":%q,"iat":%d}`, sub, iat.Unix()))
	return "e30." + payload + ".sig"
}

// storedEnv writes an environment holding token and extra lines to an INI file, as `dhcli
// login` leaves it, and returns a function that writes it again with other values.
func storedEnv(t *testing.T, endpoint string) func(token, extra string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.ini")
	t.Setenv("DH_CONFIG", path)
	return func(token, extra string) {
		ini := fmt.Sprintf("[DEFAULT]\ncurrent_environment = test\n\n[test]\ndhcore_endpoint = %s\ndhcore_api_version = v1\n"+
			"dhcore_api_level = 10\ndhcore_access_token = %s\nupdated_environment = %s\n%s",
			endpoint, token, time.Now().UTC().Format(time.RFC3339), extra)
		if err := os.WriteFile(path, []byte(ini), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// loaded loads the stored environment into Viper, as the command does when the server starts.
func loaded(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	if err := utils.RegisterIniCfgWithViper(""); err != nil {
		t.Fatal(err)
	}
}

func TestALoginInAnotherTerminalIsAdopted(t *testing.T) {
	stub := corestub.New(t)
	write := storedEnv(t, stub.URL)
	write(jwt("old", time.Now().Add(-time.Hour)), "")
	loaded(t)

	login := jwt("login", time.Now())
	write(login, "")
	env, err := EnvironmentLoader()()
	if err != nil {
		t.Fatal(err)
	}
	if env.AccessToken() != login {
		t.Errorf("token = %q, want the one the login stored", env.AccessToken())
	}
}

func TestOlderStoredTokensAreNotAdopted(t *testing.T) {
	stub := corestub.New(t)
	write := storedEnv(t, stub.URL)
	current := jwt("current", time.Now())
	write(current, "")
	loaded(t)

	// an older dhcli process writes back the token it started with
	write(jwt("older", time.Now().Add(-2*time.Hour)), "")
	env, err := EnvironmentLoader()()
	if err != nil {
		t.Fatal(err)
	}
	if env.AccessToken() != current {
		t.Errorf("token = %q, want the one in memory", env.AccessToken())
	}
}

func TestStoredBackendCredentialsAreAdoptedToo(t *testing.T) {
	stub := corestub.New(t)
	write := storedEnv(t, stub.URL)
	write("token-1", "credentials_list = dhcore_access_token,db_password\ndb_password = old-db\n")
	loaded(t)

	write("token-2", "credentials_list = dhcore_access_token,db_password\ndb_password = new-db\n")
	if _, err := EnvironmentLoader()(); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString("db_password"); got != "new-db" {
		t.Errorf("db_password = %q, want the stored new-db", got)
	}
}

func TestIssuedAt(t *testing.T) {
	at := time.Unix(1765140032, 0)
	if got, ok := issuedAt(jwt("x", at)); !ok || !got.Equal(at) {
		t.Errorf("issuedAt = %v, %v; want %v", got, ok, at)
	}
	for _, token := range []string{"", "opaque-token", "a.b.c", "e30." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"x"}`)) + ".s"} {
		if _, ok := issuedAt(token); ok {
			t.Errorf("issuedAt(%q) ok, want not a usable JWT", token)
		}
	}
}

func TestWithLoginHint(t *testing.T) {
	viper.Set("current_environment", "dev")
	t.Cleanup(viper.Reset)
	if got := withLoginHint(fmt.Errorf("refresh failed, log in again")).Error(); got != "refresh failed, log in again: run 'dhcli login -e dev'" {
		t.Errorf("hint = %q", got)
	}
	if got := withLoginHint(fmt.Errorf("connection refused")).Error(); got != "connection refused" {
		t.Errorf("other errors pass through: %q", got)
	}
}

func TestCheckIdentifier(t *testing.T) {
	for _, v := range []string{"", "my-fn", "a.b", "python+job:run", "Sales report (2026)", "a%2F", "a?b"} {
		if err := checkIdentifier(v); err != nil {
			t.Errorf("%q refused: %v", v, err)
		}
	}
	for _, v := range []string{".", "..", "a/b", "../x", `a\b`, "a\nb", "a\x00"} {
		if checkIdentifier(v) == nil {
			t.Errorf("%q accepted", v)
		}
	}
}

// TestAGivenTokenIsKept checks that the token in the environment variables of the process, which
// may be another user's, is not replaced by the stored one.
func TestAGivenTokenIsKept(t *testing.T) {
	stub := corestub.New(t)
	write := storedEnv(t, stub.URL)
	write(jwt("stored", time.Now()), "")
	t.Setenv("DHCORE_ACCESS_TOKEN", "given")
	loaded(t)
	env, err := EnvironmentLoader()()
	if err != nil {
		t.Fatal(err)
	}
	if env.AccessToken() != "given" {
		t.Errorf("token = %q, want the one given", env.AccessToken())
	}
}

func TestAnEnvironmentRegisteredAgainNeedsARestart(t *testing.T) {
	stub := corestub.New(t)
	storedEnv(t, stub.URL)(jwt("old", time.Now().Add(-time.Hour)), "")
	loaded(t)
	path := os.Getenv("DH_CONFIG")
	ini, _ := os.ReadFile(path)
	again := strings.Replace(string(ini), stub.URL, "http://other.example", 1)
	_ = os.WriteFile(path, []byte(again), 0o600)
	if _, err := EnvironmentLoader()(); err == nil || !strings.Contains(err.Error(), "restart the MCP server") {
		t.Errorf("error %v", err)
	}
	if len(stub.Requests) != 0 {
		t.Errorf("the old Core was called: %v", stub.Requests)
	}
	if now, _ := os.ReadFile(path); string(now) != again {
		t.Error("the stored environment was changed")
	}
}

// TestThePublishedEndpointIsNoNewRegistration checks that the endpoint Core publishes, which
// replaces the registered one in memory, does not lock the server out.
func TestThePublishedEndpointIsNoNewRegistration(t *testing.T) {
	stub := corestub.New(t)
	storedEnv(t, stub.URL)("token", "")
	loaded(t)
	load := EnvironmentLoader()
	viper.Set("dhcore_endpoint", stub.URL+"/") // refreshed, and the file could not be written
	for range 2 {
		if _, err := load(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestConcurrentLoads checks, with the race detector, that calls made at the same time do not read
// and write the global configuration together.
func TestConcurrentLoads(t *testing.T) {
	stub := corestub.New(t)
	storedEnv(t, stub.URL)(jwt("a", time.Now()), "")
	loaded(t)
	load := EnvironmentLoader()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := load(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

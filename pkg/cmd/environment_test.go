// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dhcli/internal/corestub"
)

// wellKnown answers Core's configuration on stub, as a Core of API level 10.
func wellKnown(stub *corestub.Server) {
	stub.Handle("GET", "/.well-known/configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"dhcore_api_level":"10","dhcore_api_version":"v1","dhcore_name":"test"}`))
	})
	stub.Handle("GET", "/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	})
}

// TestEnvOnlyReadOnly checks that a job configured by environment variables alone works where
// the ini file cannot be written.
func TestEnvOnlyReadOnly(t *testing.T) {
	stub := corestub.New(t)
	wellKnown(stub)
	stub.Seed("/-/p1/artifacts", map[string]any{"name": "a1", "kind": "artifact"})
	dir := t.TempDir()
	readOnly(t, dir)
	t.Setenv("DHCORE_ENDPOINT", stub.URL)
	t.Setenv("DHCORE_ACCESS_TOKEN", "t")

	out, err := execute(t, filepath.Join(dir, "config.ini"), "", "get", "artifact", "id1", "-p", "p1", "-o", "json")
	if err != nil || !strings.Contains(out, `"name": "a1"`) {
		t.Fatalf("get: %v\n%s", err, out)
	}
	if got := stub.Last("GET").Auth; got != "Bearer t" {
		t.Errorf("Authorization %q", got)
	}
}

// TestNoEndpoint checks the error of a command that needs Core where nothing names one, and
// that a command that needs no Core still runs.
func TestNoEndpoint(t *testing.T) {
	stub := corestub.New(t)
	t.Setenv("DHCORE_ENDPOINT", "")
	path := filepath.Join(t.TempDir(), "config.ini")

	for _, args := range [][]string{{"get", "artifact", "id1", "-p", "p1"}, {"login", "--pat", "p"}} {
		if _, err := execute(t, path, "", args...); err == nil || !strings.HasPrefix(err.Error(), `no Core endpoint for environment "default"`) {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, err := execute(t, path, "", "completion", "bash"); err != nil {
		t.Errorf("completion: %v", err)
	}
	if n := len(stub.Requests); n != 0 {
		t.Errorf("%d requests to Core", n)
	}
}

// TestRefreshReadOnly checks that an expired token is refreshed and used where the ini file
// cannot be written, while `dhcli refresh`, which is for storing the token, fails.
func TestRefreshReadOnly(t *testing.T) {
	stub := corestub.New(t)
	tokenEndpoint(stub, http.StatusOK, tokenResponse)
	stub.Seed("/-/p1/artifacts", map[string]any{"name": "a1", "kind": "artifact"})
	expired := loginIni(stub, false) + "dhcore_refresh_token = rt0\ndhcore_expires_at = " +
		time.Now().Add(-time.Hour).UTC().Format(time.RFC3339) + "\n"

	out, _, err := dhcliWith(t, stub, setup{ini: expired, mode: 0o400}, "get", "artifact", "id1", "-p", "p1")
	if err != nil {
		t.Fatalf("get: %v\n%s", err, out)
	}
	if form := tokenRequest(t, stub); form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "rt0" {
		t.Errorf("token request %v, want a refresh with rt0", form)
	}
	if got := stub.Last("GET").Auth; got != "Bearer at" {
		t.Errorf("Authorization %q, want the refreshed token", got)
	}

	if _, _, err := dhcliWith(t, stub, setup{ini: expired, mode: 0o400}, "refresh"); err == nil {
		t.Error("refresh succeeded without storing the token")
	}
}

// TestIniErrors checks that an ini file that cannot be read or written is an error of the
// command, not an exit.
func TestIniErrors(t *testing.T) {
	stub := corestub.New(t)
	for _, args := range [][]string{{"use", "test"}, {"remove", "test"}, {"list-env"}} {
		if _, _, err := dhcliWith(t, stub, setup{mode: 0o200}, args...); err == nil || !strings.Contains(err.Error(), "read ini file") {
			t.Errorf("unreadable, %v: %v", args, err)
		}
	}
	wellKnown(stub)
	for _, args := range [][]string{{"use", "test"}, {"register", stub.URL, "-e", "test"}} {
		if _, _, err := dhcliWith(t, stub, setup{mode: 0o400}, args...); err == nil || !strings.Contains(err.Error(), "update ini file") {
			t.Errorf("read-only, %v: %v", args, err)
		}
	}
}

// TestLoginCannotSave checks that login fails when it cannot store the credentials.
func TestLoginCannotSave(t *testing.T) {
	clearLoginEnv(t)
	stub := corestub.New(t)
	tokenEndpoint(stub, http.StatusOK, tokenResponse)
	_, _, err := dhcliWith(t, stub, setup{ini: loginIni(stub, true), mode: 0o400}, "login", "--pat", "p1")
	if err == nil || !strings.Contains(err.Error(), "logged in, but the credentials could not be saved") {
		t.Errorf("login: %v", err)
	}
}

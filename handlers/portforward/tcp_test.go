// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package portforward

import (
	"encoding/base64"
	"slices"
	"testing"
	"time"
)

func TestTunnelEndpoint(t *testing.T) {
	for _, c := range []struct{ in, scheme, host string }{
		{"https://proxy.example.com", "https", "tunnel.proxy.example.com"},
		{"http://proxy.local:8080/", "http", "tunnel.proxy.local:8080"},
	} {
		scheme, host, err := tunnelEndpoint(c.in)
		if err != nil || scheme != c.scheme || host != c.host {
			t.Errorf("%s: got %s %s %v", c.in, scheme, host, err)
		}
	}
	for _, in := range []string{"", "ftp://proxy.example.com", "https://192.168.49.2:30080", "http://[::1]:8080"} {
		if _, _, err := tunnelEndpoint(in); err == nil {
			t.Errorf("%q: expected an error", in)
		}
	}
}

func TestTCPListenAddresses(t *testing.T) {
	for _, in := range []string{"", "localhost", "127.0.0.1"} {
		if got, err := tcpListenAddresses(in, false); err != nil || !slices.Equal(got, []string{"127.0.0.1", "::1"}) {
			t.Errorf("%q: got %v, %v", in, got, err)
		}
	}
	if got, err := tcpListenAddresses("::1", false); err != nil || !slices.Equal(got, []string{"::1"}) {
		t.Errorf("::1: got %v, %v", got, err)
	}
	if _, err := tcpListenAddresses("0.0.0.0", false); err == nil {
		t.Error("0.0.0.0 without --allow-remote-bind: expected an error")
	}
	if got, err := tcpListenAddresses("0.0.0.0", true); err != nil || !slices.Equal(got, []string{"0.0.0.0"}) {
		t.Errorf("0.0.0.0 allowed: got %v, %v", got, err)
	}
	if _, err := tcpListenAddresses("my-host", true); err == nil {
		t.Error("a host name: expected an error")
	}
}

func TestSessionEnd(t *testing.T) {
	stored := time.Unix(1_900_000_000, 0)
	exp := time.Unix(1_800_000_000, 0)
	token := "e30." + base64.RawURLEncoding.EncodeToString([]byte(`{"exp":1800000000}`)) + ".sig"
	if got := sessionEnd(token, stored); !got.Equal(exp) {
		t.Errorf("from the claims: got %v", got)
	}
	if got := sessionEnd("opaque", stored); !got.Equal(stored) {
		t.Errorf("opaque token: got %v", got)
	}
	if got := roundLeft(65*time.Minute + 20*time.Second); got != "1h5m" {
		t.Errorf("roundLeft: got %q", got)
	}
}

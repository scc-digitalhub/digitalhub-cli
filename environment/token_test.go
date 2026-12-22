// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package environment

import (
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"dhcli/keys"

	"github.com/spf13/viper"
)

func setTokens(access string, expiresAt time.Time) {
	viper.Set(keys.DhCoreAccessToken, access)
	if expiresAt.IsZero() {
		viper.Set(keys.DhCoreExpiresAt, "")
	} else {
		viper.Set(keys.DhCoreExpiresAt, expiresAt.UTC().Format(time.RFC3339))
	}
}

func newTestSource(now *time.Time, refresh func() error) *TokenSource {
	ts := &TokenSource{refresh: refresh, now: func() time.Time { return *now }}
	ts.load()
	return ts
}

func TestTokenSourceRefreshesBeforeExpiry(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)
	setTokens("t1", now.Add(10*time.Minute))

	calls := 0
	ts := newTestSource(&now, func() error {
		calls++
		setTokens("t2", now.Add(10*time.Minute))
		return nil
	})

	if tok, err := ts.Token(); err != nil || tok != "t1" || calls != 0 {
		t.Fatalf("fresh token: got %q, %v, %d refreshes", tok, err, calls)
	}

	now = now.Add(9*time.Minute + 30*time.Second) // inside the margin, not expired
	if tok, err := ts.Token(); err != nil || tok != "t2" || calls != 1 {
		t.Fatalf("near expiry: got %q, %v, %d refreshes", tok, err, calls)
	}
	if tok, _ := ts.Token(); tok != "t2" || calls != 1 {
		t.Fatalf("after refresh: got %q, %d refreshes", tok, calls)
	}
}

func TestTokenSourceRefreshFailure(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)
	setTokens("t1", now.Add(10*time.Minute))

	calls := 0
	fail := true
	ts := newTestSource(&now, func() error {
		calls++
		if fail {
			return errors.New("boom")
		}
		setTokens("t2", now.Add(10*time.Minute))
		return nil
	})

	// Refresh fails while the token is still valid: keep using it, throttled.
	now = now.Add(9*time.Minute + 30*time.Second)
	for i := 0; i < 3; i++ {
		if tok, err := ts.Token(); err != nil || tok != "t1" {
			t.Fatalf("valid token after failed refresh: got %q, %v", tok, err)
		}
	}
	if calls != 1 {
		t.Fatalf("expected throttled refresh, got %d attempts", calls)
	}

	// Expired and still failing: error out.
	now = now.Add(time.Minute)
	if _, err := ts.Token(); err == nil {
		t.Fatal("expected error for expired token")
	}
	if calls != 2 {
		t.Fatalf("expected a retry after the interval, got %d attempts", calls)
	}

	// Endpoint recovers: the session keeps working.
	fail = false
	now = now.Add(tokenRefreshRetryInterval)
	if tok, err := ts.Token(); err != nil || tok != "t2" {
		t.Fatalf("after recovery: got %q, %v", tok, err)
	}
}

func TestTokenSourceShortLivedAndUnknownExpiry(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)

	// Lifetime shorter than the margin must not refresh on every request.
	setTokens("t1", now.Add(30*time.Second))
	calls := 0
	ts := newTestSource(&now, func() error {
		calls++
		setTokens("t2", time.Time{}) // no expiry reported
		viper.Set(keys.DhCoreExpiresAt, now.Add(-time.Hour).UTC().Format(time.RFC3339))
		return nil
	})
	if tok, _ := ts.Token(); tok != "t1" || calls != 0 {
		t.Fatalf("short-lived: got %q, %d refreshes", tok, calls)
	}

	// Refresh that yields no newer expiry: use the token, stop scheduling.
	now = now.Add(20 * time.Second)
	for i := 0; i < 2; i++ {
		if tok, err := ts.Token(); err != nil || tok != "t2" {
			t.Fatalf("unknown expiry: got %q, %v", tok, err)
		}
	}
	if calls != 1 {
		t.Fatalf("expected a single refresh, got %d", calls)
	}

	// Startup with an expired token triggers an immediate refresh.
	setTokens("old", now.Add(-time.Minute))
	ts = newTestSource(&now, func() error {
		setTokens("new", now.Add(time.Hour))
		return nil
	})
	if tok, err := ts.Token(); err != nil || tok != "new" {
		t.Fatalf("expired at startup: got %q, %v", tok, err)
	}
}

// jwt returns an unsigned JWT with the given iat and exp claims.
func jwt(name string, iat, exp time.Time) string {
	payload := fmt.Sprintf(`{"sub":%q,"iat":%d,"exp":%d}`, name, iat.Unix(), exp.Unix())
	return "e30." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".sig"
}

func TestTokenSourceInvalidateOnlyTheRejectedToken(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)
	setTokens("t1", now.Add(time.Hour))

	calls := 0
	ts := newTestSource(&now, func() error {
		calls++
		setTokens(fmt.Sprintf("t%d", calls+1), now.Add(time.Hour))
		return nil
	})

	// Two tunnels refused with t1 at once: one renewal only.
	ts.Invalidate("t1")
	if tok, err := ts.Token(); err != nil || tok != "t2" || calls != 1 {
		t.Fatalf("after a 401: got %q, %v, %d refreshes", tok, err, calls)
	}
	ts.Invalidate("t1")
	if tok, _ := ts.Token(); tok != "t2" || calls != 1 {
		t.Fatalf("second 401 with the old token: got %q, %d refreshes", tok, calls)
	}
}

func TestTokenSourceInvalidateFailedRefreshIsThrottled(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)
	setTokens("t1", now.Add(time.Hour))

	calls := 0
	ts := newTestSource(&now, func() error { calls++; return errors.New("boom") })
	for i := 0; i < 3; i++ {
		ts.Invalidate("t1")
		if tok, err := ts.Token(); err != nil || tok != "t1" {
			t.Fatalf("token still valid by its expiry: got %q, %v", tok, err)
		}
	}
	if calls != 1 {
		t.Fatalf("expected a throttled refresh, got %d attempts", calls)
	}
}

func TestTokenSourceMarginOnLifetime(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)
	margin := 5 * time.Minute

	// A one-hour token loaded with 4 minutes left is inside the margin: renewed at once, not
	// halved on what is left.
	old := jwt("old", now.Add(-56*time.Minute), now.Add(4*time.Minute))
	setTokens(old, now.Add(4*time.Minute))
	calls := 0
	fresh := jwt("fresh", now, now.Add(time.Hour))
	ts := &TokenSource{margin: margin, now: func() time.Time { return now }, refresh: func() error {
		calls++
		setTokens(fresh, now.Add(time.Hour))
		return nil
	}}
	ts.load()
	if tok, err := ts.Token(); err != nil || tok != fresh || calls != 1 {
		t.Fatalf("inside the margin: got %v, %d refreshes", err, calls)
	}

	// A token living less than twice the margin is renewed at half its lifetime.
	short := jwt("short", now, now.Add(6*time.Minute))
	setTokens(short, now.Add(6*time.Minute))
	ts.load()
	if want := now.Add(3 * time.Minute); !ts.refreshAt.Equal(want) {
		t.Fatalf("short-lived: refresh at %v, want %v", ts.refreshAt, want)
	}
}

func TestTokenSourceMarginRefreshesAnAdoptedStaleToken(t *testing.T) {
	defer viper.Reset()
	now := time.Now().Truncate(time.Second)
	old := jwt("old", now.Add(-time.Hour), now.Add(-time.Minute))
	setTokens(old, now.Add(-time.Minute))

	// The first refresh adopts a token another process stored, with 3 minutes left; the margin
	// is 5: a second refresh asks for a new one.
	adopted := jwt("adopted", now.Add(-57*time.Minute), now.Add(3*time.Minute))
	fresh := jwt("fresh", now, now.Add(time.Hour))
	calls := 0
	ts := &TokenSource{margin: 5 * time.Minute, now: func() time.Time { return now }, refresh: func() error {
		calls++
		if calls == 1 {
			setTokens(adopted, now.Add(3*time.Minute))
		} else {
			setTokens(fresh, now.Add(time.Hour))
		}
		return nil
	}}
	ts.load()
	if tok, err := ts.Token(); err != nil || tok != fresh || calls != 2 {
		t.Fatalf("adopted stale token: got fresh=%v, %v, %d refreshes", tok == fresh, err, calls)
	}
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package environment

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dhcli/handlers/utils"
	"dhcli/keys"

	"github.com/spf13/viper"
)

const (
	// tokenRefreshMargin is how long before expiry the access token is renewed.
	tokenRefreshMargin = 60 * time.Second
	// tokenRefreshRetryInterval throttles refresh attempts after a failure, so
	// a broken token endpoint is not hit once per proxied request.
	tokenRefreshRetryInterval = 10 * time.Second
)

// TokenSource hands out the access token for a long-lived session, renewing it
// shortly before it expires. Tokens are never revoked, so checking the expiry
// before each request is enough to keep the session alive: no request is ever
// retried.
//
// It reads and writes Viper, which is not safe for concurrent use: callers
// must serialize calls to Token together with any other Viper access.
type TokenSource struct {
	token     string
	expiresAt time.Time // zero: expiry unknown, the token is used as-is
	refreshAt time.Time // zero: never refresh proactively
	retryAt   time.Time // no refresh attempt before this instant
	lastErr   error
	margin    time.Duration // renew this long before expiry; 0: tokenRefreshMargin
	forced    bool          // Invalidate asked for a renewal

	refresh func() error
	now     func() time.Time
}

// NewTokenSource returns a TokenSource on the environment's credentials.
func NewTokenSource() *TokenSource {
	return NewTokenSourceWithMargin(0)
}

// NewTokenSourceWithMargin is NewTokenSource renewing the token margin before it expires
// (0: the default margin). TCP tunnels use a longer margin: a tunnel lasts until the token
// it was opened with expires, so a new tunnel is opened with a token that has some life left.
func NewTokenSourceWithMargin(margin time.Duration) *TokenSource {
	ts := &TokenSource{refresh: utils.RefreshTokens, now: time.Now, margin: margin}
	ts.load()
	return ts
}

// ExpiresAt returns when the current token expires; zero when unknown.
func (ts *TokenSource) ExpiresAt() time.Time { return ts.expiresAt }

// Invalidate makes the next Token call renew the token, after rejected was refused (401). It
// does nothing when the current token is no longer rejected: it was renewed meanwhile, for
// another caller refused at the same time. The refresh adopts a token another process stored
// before asking Core for a new one, and failed attempts are still throttled.
func (ts *TokenSource) Invalidate(rejected string) {
	if ts.token != rejected {
		return
	}
	ts.refreshAt = ts.now()
	ts.forced = true
}

// load reads the current token and its expiry from Viper and schedules the
// next refresh.
func (ts *TokenSource) load() {
	now := ts.now()
	ts.token = viper.GetString(keys.DhCoreAccessToken)
	ts.expiresAt = time.Time{}
	ts.refreshAt = time.Time{}

	if s := viper.GetString(keys.DhCoreExpiresAt); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			ts.expiresAt = t
		}
	}

	if ts.token == "" {
		// Nothing usable: a refresh is the only way to get a token.
		ts.expiresAt = now
		ts.refreshAt = now
		return
	}
	if ts.expiresAt.IsZero() {
		return
	}

	// Renew ahead of expiry, but never earlier than half the remaining
	// lifetime, so short-lived tokens are not refreshed on every request.
	lead := tokenRefreshMargin
	lifetime := time.Duration(0)
	if ts.margin > 0 {
		// An explicit margin holds for a token loaded with less life left, which is renewed at
		// once: it is halved on the token's whole lifetime, from its claims, not on what is left.
		lead, lifetime = ts.margin, tokenLifetime(ts.token)
	}
	if lifetime > 0 {
		if lifetime < 2*lead {
			lead = lifetime / 2
		}
	} else if remaining := ts.expiresAt.Sub(now); remaining < 2*lead {
		lead = max(remaining/2, 0)
	}
	ts.refreshAt = ts.expiresAt.Add(-lead)
}

// tokenLifetime returns the lifetime of a JWT, exp - iat from its claims (not verified); 0
// when the token is not a JWT or carries neither.
func tokenLifetime(token string) time.Duration {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0
	}
	var claims struct {
		Exp float64 `json:"exp"`
		Iat float64 `json:"iat"`
	}
	if json.Unmarshal(b, &claims) != nil || claims.Exp <= claims.Iat || claims.Iat <= 0 {
		return 0
	}
	return time.Duration((claims.Exp - claims.Iat) * float64(time.Second))
}

// Token returns a valid access token, refreshing it first when it is about to
// expire. A failed refresh is tolerated for as long as the current token is
// still valid; once it has expired an error is returned.
func (ts *TokenSource) Token() (string, error) {
	now := ts.now()

	if !ts.refreshAt.IsZero() && !now.Before(ts.refreshAt) && !now.Before(ts.retryAt) {
		logger := utils.GetGlobalLogger()
		prevExpiry, prevToken, forced := ts.expiresAt, ts.token, ts.forced
		ts.forced = false
		err := ts.refresh()
		// Reload even on error: tokens may have been renewed but not persisted.
		ts.load()
		if ts.margin > 0 && err == nil && ts.token != prevToken && !now.Before(ts.refreshAt) {
			// Adopted a token another process stored, which expires within the margin too:
			// that refresh skips the adoption and asks Core.
			err = ts.refresh()
			ts.load()
		}

		switch {
		case err == nil && !ts.expiresAt.After(prevExpiry):
			// Renewed without a new expiry: nothing to schedule on.
			ts.expiresAt = time.Time{}
			ts.refreshAt = time.Time{}
			ts.lastErr = nil
			logger.Debug("Access token refreshed (expiry unknown)")
		case !now.Before(ts.refreshAt) || (forced && err != nil && ts.token == prevToken):
			// Still due: the refresh did not produce a fresh token.
			ts.retryAt = now.Add(tokenRefreshRetryInterval)
			ts.lastErr = err
			logger.Warn(fmt.Sprintf("Access token refresh failed: %v", err))
		default:
			ts.lastErr = nil
			if err != nil {
				logger.Warn(fmt.Sprintf("Access token refreshed with errors: %v", err))
			}
			logger.Debug(fmt.Sprintf("Access token refreshed, valid until %s", ts.expiresAt.Format(time.RFC3339)))
		}
	}

	if ts.token == "" || (!ts.expiresAt.IsZero() && !now.Before(ts.expiresAt)) {
		if ts.lastErr != nil {
			return "", fmt.Errorf("access token expired and refresh failed: %w", ts.lastErr)
		}
		return "", fmt.Errorf("access token expired – please log in again")
	}
	return ts.token, nil
}

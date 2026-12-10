// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package environment

import (
	"fmt"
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

	refresh func() error
	now     func() time.Time
}

// NewTokenSource returns a TokenSource on the environment's credentials.
func NewTokenSource() *TokenSource {
	ts := &TokenSource{refresh: utils.RefreshTokens, now: time.Now}
	ts.load()
	return ts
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
	if remaining := ts.expiresAt.Sub(now); remaining < 2*lead {
		lead = max(remaining/2, 0)
	}
	ts.refreshAt = ts.expiresAt.Add(-lead)
}

// Token returns a valid access token, refreshing it first when it is about to
// expire. A failed refresh is tolerated for as long as the current token is
// still valid; once it has expired an error is returned.
func (ts *TokenSource) Token() (string, error) {
	now := ts.now()

	if !ts.refreshAt.IsZero() && !now.Before(ts.refreshAt) && !now.Before(ts.retryAt) {
		logger := utils.GetGlobalLogger()
		prevExpiry := ts.expiresAt
		err := ts.refresh()
		// Reload even on error: tokens may have been renewed but not persisted.
		ts.load()

		switch {
		case err == nil && !ts.expiresAt.After(prevExpiry):
			// Renewed without a new expiry: nothing to schedule on.
			ts.expiresAt = time.Time{}
			ts.refreshAt = time.Time{}
			ts.lastErr = nil
			logger.Debug("Access token refreshed (expiry unknown)")
		case !now.Before(ts.refreshAt):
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

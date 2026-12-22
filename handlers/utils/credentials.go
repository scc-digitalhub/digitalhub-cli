// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dhcli/keys"

	"github.com/gofrs/flock"
	"github.com/spf13/viper"
	"gopkg.in/ini.v1"
)

// authMode describes how the current environment is authenticated.
type authMode int

const (
	authModePublic authMode = iota // no credentials configured
	authModeOAuth2                 // bearer token (access_token / refresh_token)
	authModeBasic                  // HTTP Basic auth (user + password)
)

// detectAuthMode returns the active authentication mode based on what is
// currently stored in Viper.
func detectAuthMode() authMode {
	if viper.GetString(keys.DhCoreAccessToken) != "" || viper.GetString(keys.DhCoreRefreshToken) != "" {
		return authModeOAuth2
	}
	if viper.GetString(keys.DhCoreUser) != "" && viper.GetString(keys.DhCorePassword) != "" {
		return authModeBasic
	}
	return authModePublic
}

// CheckCredentials probes GET /api/auth to validate the current credentials.
//
// Three auth modes are supported:
//   - OAuth2  (DHCORE_ACCESS_TOKEN or DHCORE_REFRESH_TOKEN present): sends a
//     Bearer header; on 401 attempts a refresh_token grant and persists the new
//     tokens.
//   - Basic   (DHCORE_USER + DHCORE_PASSWORD present): sends an Authorization:
//     Basic header; on 401 returns an error because the credentials are wrong
//     and cannot be auto-renewed.
//   - Public  (nothing configured): sends no Authorization header; on 401
//     returns nil and lets the real operation surface its own error.
//
// Any non-401 response (including network errors) is treated as "proceed" so
// that transient server issues do not block the caller.
func CheckCredentials() error {
	endpoint := viper.GetString(keys.DhCoreEndpoint)
	if endpoint == "" {
		return nil
	}

	logger.Info(fmt.Sprintf("Checking credentials for %v ...", endpoint))

	authURL := strings.TrimRight(endpoint, "/") + "/api/auth"

	client := GetDebugHTTPClient()
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	req, err := http.NewRequest(http.MethodGet, authURL, nil)
	if err != nil {
		return nil // misconfigured URL; let the real call fail
	}

	mode := detectAuthMode()
	switch mode {
	case authModeOAuth2:
		// If expires_at is set and the token expires within 5 minutes, refresh
		// proactively without hitting the remote endpoint.
		if expiresAtStr := viper.GetString(keys.DhCoreExpiresAt); expiresAtStr != "" {
			if expiresAt, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
				if time.Until(expiresAt) < 5*time.Minute {
					logger.Info("Token already expired or expires soon, refresh ...")
					return RefreshTokens()
				}
			}
		}
		if tok := viper.GetString(keys.DhCoreAccessToken); tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	case authModeBasic:
		req.SetBasicAuth(viper.GetString(keys.DhCoreUser), viper.GetString(keys.DhCorePassword))
	case authModePublic:
		// no Authorization header
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil // network error; let the real call fail
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusUnauthorized {
		return nil
	}

	switch mode {
	case authModeOAuth2:
		return RefreshTokens()
	case authModeBasic:
		return fmt.Errorf("authentication failed: invalid username or password")
	default: // authModePublic
		return nil // no credentials to renew; let the real call fail
	}
}

// RefreshTokens renews the access token. Unlike
// DoRefresh it first checks the ini file: another dhcli process may already
// have refreshed, and when refresh tokens rotate the copy held in memory is
// then no longer valid. Tokens found there are adopted, and the grant is
// skipped when they are still fresh.
//
// The check and the refresh run under the refresh lock (LockRefresh): refresh tokens are single
// use, so two processes refreshing with the same one would leave one of them logged out.
func RefreshTokens() error {
	unlock := LockRefresh()
	defer unlock()
	if adoptStoredTokens() {
		return nil
	}
	return doRefresh()
}

// refreshLockWait bounds the wait for another process's refresh: a refresh takes at most the
// token request's timeout.
const refreshLockWait = 30 * time.Second

// LockRefresh takes the lock that serializes token refreshes across dhcli processes, a lock file
// next to the ini file, and returns its release. The operating system releases it when a process
// ends, so a crash leaves no stale lock. When the lock cannot be taken (read-only directory,
// another process holding it for too long), it goes on without it.
func LockRefresh() (unlock func()) {
	lock := flock.New(GetIniPath() + ".lock")
	ctx, cancel := context.WithTimeout(context.Background(), refreshLockWait)
	defer cancel()
	ok, err := lock.TryLockContext(ctx, 100*time.Millisecond)
	if err != nil || !ok {
		logger.Debug(fmt.Sprintf("Refreshing without the refresh lock %s: %v", lock.Path(), err))
		return func() {}
	}
	return func() { _ = lock.Unlock() }
}

// adoptStoredTokens loads the tokens of the current environment from the ini
// file into Viper when they are newer than the ones in memory. It returns
// true when the adopted access token is still valid for more than a minute.
func adoptStoredTokens() bool {
	cfg, err := ini.Load(GetIniPath())
	if err != nil {
		return false
	}
	env := viper.GetString(keys.CurrentEnvironment)
	if env == "" || !cfg.HasSection(env) {
		return false
	}
	sec := cfg.Section(env)

	stored, err := time.Parse(time.RFC3339, sec.Key(keys.DhCoreExpiresAt).String())
	if err != nil || sec.Key(keys.DhCoreAccessToken).String() == "" {
		return false
	}
	if current, err := time.Parse(time.RFC3339, viper.GetString(keys.DhCoreExpiresAt)); err == nil && !stored.After(current) {
		return false
	}

	for _, k := range []string{keys.DhCoreAccessToken, keys.DhCoreRefreshToken, keys.DhCoreIdToken, keys.DhCoreExpiresAt} {
		if v := sec.Key(k).String(); v != "" {
			viper.Set(k, v)
		}
	}
	logger.Debug("Adopted newer tokens from the ini file")
	return time.Until(stored) > time.Minute
}

// DoRefresh performs a refresh_token grant against the OAuth2 token endpoint
// and persists the resulting tokens to viper and the ini file, under the refresh lock.
func DoRefresh() error {
	unlock := LockRefresh()
	defer unlock()
	return doRefresh()
}

func doRefresh() error {
	logger.Info(fmt.Sprintf("Refreshing credentials for %v ...", viper.GetString(keys.DhCoreEndpoint)))

	refreshToken := viper.GetString(keys.DhCoreRefreshToken)
	if refreshToken == "" {
		return fmt.Errorf("session expired and no refresh token available – please log in again")
	}

	EnsureEnvironmentKeys(keys.OAuth2TokenEndpoint, keys.DhCoreClientId)
	tokenURL := viper.GetString(keys.OAuth2TokenEndpoint)
	if tokenURL == "" {
		return fmt.Errorf("oauth2_token_endpoint not configured – please log in again")
	}

	clientID := viper.GetString(keys.DhCoreClientId)

	raw := viper.GetString(keys.OAuth2ScopesSupported)
	var scopes []string
	if raw != "" {
		for _, s := range strings.FieldsFunc(raw, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\n' || r == '\t'
		}) {
			if s != "" {
				scopes = append(scopes, s)
			}
		}
	}

	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", clientID)
	data.Set("refresh_token", refreshToken)
	if len(scopes) > 0 {
		data.Set("scope", strings.Join(scopes, " "))
	}

	client := GetDebugHTTPClient()
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	resp, err := client.Post(tokenURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("token refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read refresh response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token refresh failed (%s) – please log in again", resp.Status)
	}

	credKeys, err := ApplyTokenResponse(body)
	if err != nil {
		return fmt.Errorf("failed to apply token response: %w", err)
	}
	credKeys = append(credKeys, keys.CredentialsList)
	// The new tokens are in Viper: the command goes on even when the ini file is read-only.
	if err := PersistCurrentEnv(credKeys); err != nil {
		logger.Warn(fmt.Sprintf("cannot save the refreshed tokens: %v; they are used for this command only", err))
	}

	return nil
}

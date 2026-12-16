// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"dhcli/environment"
	"dhcli/handlers/utils"
	"dhcli/keys"

	"github.com/spf13/viper"
	"gopkg.in/ini.v1"
)

// EnvironmentLoader returns the Loader for the environment loaded into Viper, as the commands
// use it. Before every load it adopts the credentials other dhcli processes stored, so a `dhcli
// login` in a terminal takes effect without restarting the server. Loads run one at a time:
// they read and write Viper, which is process-global, and may rewrite the INI file.
func EnvironmentLoader() Loader {
	var mu sync.Mutex
	// as the server was started with: the file may have changed since it was read
	started := normalized(viper.GetString(keys.DhCoreEndpoint))
	return func() (*environment.Env, error) {
		mu.Lock()
		defer mu.Unlock()
		if err := syncStoredCredentials(started); err != nil {
			return nil, err
		}
		env, err := environment.Load()
		if err != nil {
			return nil, withLoginHint(err)
		}
		return env, nil
	}
}

// withLoginHint adds the login command to errors that need a new login. The next call picks up
// the new tokens without a restart. Other errors pass through unchanged.
func withLoginHint(err error) error {
	if !strings.Contains(err.Error(), "log in again") {
		return err
	}
	return fmt.Errorf("%w: run 'dhcli login -e %s'", err, viper.GetString(keys.CurrentEnvironment))
}

// tokenKeys are the credentials every OAuth2 environment stores. The stored credentials_list
// names the others (backend credentials, for example).
var tokenKeys = []string{keys.DhCoreAccessToken, keys.DhCoreRefreshToken, keys.DhCoreIdToken, keys.DhCoreExpiresAt}

// syncStoredCredentials loads the environment's stored credentials into memory. Every dhcli
// process saves its tokens in the INI after a login or a refresh, so the INI holds the newest.
// A server that kept its own would refresh with a rotated refresh token, and write its stale
// tokens over the newer ones.
//
// Stored tokens issued before the ones in memory are skipped, since an older process may still
// write its tokens back. Expiry dates cannot order them: a login does not update
// dhcore_expires_at.
func syncStoredCredentials(started string) error {
	cfg, err := ini.Load(utils.GetIniPath())
	if err != nil {
		return nil // nothing stored to sync with; loading the environment reports problems
	}
	env := viper.GetString(keys.CurrentEnvironment)
	if env == "" || !cfg.HasSection(env) {
		return nil
	}
	sec := cfg.Section(env)
	// the stored endpoint also changes when dhcli saves the one Core publishes, as in memory
	if now := storedEndpoint(); now != "" && now != started && now != normalized(viper.GetString(keys.DhCoreEndpoint)) {
		return fmt.Errorf("environment %q was registered again, for %s: restart the MCP server", env, now)
	}
	if os.Getenv(strings.ToUpper(keys.DhCoreAccessToken)) != "" {
		return nil // given to this process: the stored ones may be another user's
	}

	stored := sec.Key(keys.DhCoreAccessToken).String()
	current := viper.GetString(keys.DhCoreAccessToken)
	if stored == "" || stored == current {
		return nil
	}
	if storedAt, ok := issuedAt(stored); ok {
		if currentAt, ok := issuedAt(current); ok && storedAt.Before(currentAt) {
			return nil
		}
	}

	names := append([]string{}, tokenKeys...)
	names = append(names, utils.SplitCSV(sec.Key(keys.CredentialsList).String())...)
	for _, name := range names {
		if v := sec.Key(name).String(); v != "" {
			viper.Set(name, v)
		}
	}
	return nil
}

// storedEndpoint returns the endpoint of the environment in the INI file, "" when there is none or
// an environment variable gives it.
func storedEndpoint() string {
	if os.Getenv(strings.ToUpper(keys.DhCoreEndpoint)) != "" {
		return ""
	}
	cfg, err := ini.Load(utils.GetIniPath())
	if err != nil {
		return ""
	}
	return normalized(cfg.Section(viper.GetString(keys.CurrentEnvironment)).Key(keys.DhCoreEndpoint).String())
}

func normalized(endpoint string) string { return strings.TrimRight(endpoint, "/") }

// issuedAt returns the iat claim of a JWT, without checking its signature: it only orders two
// tokens of the same user.
func issuedAt(token string) (time.Time, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}, false
	}
	var claims struct {
		IssuedAt *float64 `json:"iat"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.IssuedAt == nil {
		return time.Time{}, false
	}
	return time.Unix(int64(*claims.IssuedAt), 0), true
}

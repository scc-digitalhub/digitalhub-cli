// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package register is `dhcli register`: add an environment, reading the configuration its Core
// publishes.
package register

import (
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"dhcli/handlers/utils"
	"dhcli/keys"

	"gopkg.in/ini.v1"
)

// RegisterHandler registers the core instance at endpoint as environment env.
// Re-registering an existing environment refreshes its config and keeps its
// credentials; overwrite wipes the whole registration first.
func Run(env string, endpoint string, force bool, overwrite bool) error {
	if endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if !strings.HasSuffix(endpoint, "/") {
		endpoint += "/"
	}

	cfg, err := utils.LoadIni(true)
	if err != nil {
		return err
	}

	// 1. Fetch core config
	config, err := utils.FetchConfig(endpoint + ".well-known/configuration")
	if err != nil {
		return fmt.Errorf("fetching configuration failed: %w", err)
	}

	if env == "" || env == "null" {
		env = utils.GetStringValue(config, keys.DhCoreName)
		if env == "" {
			return fmt.Errorf("environment not specified and not defined in core configuration")
		}
	}

	// With --overwrite, wipe the whole registration (config and credentials)
	// and register the environment as new.
	if overwrite && cfg.HasSection(env) {
		cfg.DeleteSection(env)
		log.Printf("Section '%v' wiped, including credentials (--overwrite).\n", env)
	}

	// 2. Check for endpoint conflict before clearing section
	endpointChanged := false
	if cfg.HasSection(env) {
		existingSection := cfg.Section(env)
		if existingSection.HasKey(keys.DhCoreEndpoint) {
			existingEndpoint := existingSection.Key(keys.DhCoreEndpoint).String()
			// Normalize both endpoints by removing trailing slashes for comparison
			normalizedExisting := strings.TrimSuffix(existingEndpoint, "/")
			normalizedNew := strings.TrimSuffix(endpoint, "/")
			endpointChanged = normalizedExisting != normalizedNew
			if endpointChanged && !force {
				return fmt.Errorf("environment '%v' already exists with different endpoint: %v (new: %v). Use --force to override", env, existingEndpoint, endpoint)
			}
		}
		if endpointChanged {
			log.Printf("Section '%v' already exists with a different endpoint, replacing it (--force).\n", env)
		} else {
			log.Printf("Section '%v' already exists, refreshing its configuration and keeping any stored credentials.\n", env)
		}
	}

	// 3. Clear section if it exists, keeping the stored credentials unless the
	// endpoint changed: they must never be sent to a different server.
	section := cfg.Section(env)
	credentials := credentialValues(section)
	if endpointChanged && len(credentials) > 0 {
		log.Printf("Endpoint changed: stored credentials for '%v' were removed, run 'dhcli login' again.\n", env)
		credentials = nil
	}
	for _, k := range section.Keys() {
		section.DeleteKey(k.Name())
	}

	// 4. Reflect config keys
	for k, v := range config {
		section.NewKey(k, utils.ReflectValue(v))
	}

	// 5. Check API level
	apiLevel := utils.GetStringValue(config, keys.ApiLevelKey)
	apiLevelInt, err := strconv.Atoi(apiLevel)
	if err != nil {
		log.Println("WARNING: API level not valid or missing.")
	} else if apiLevelInt < keys.MinApiLevel {
		log.Printf("WARNING: API level %v < minimum required %v\n", apiLevelInt, keys.MinApiLevel)
	}

	// 6. Fetch and reflect OpenID config
	openIdConfig, err := utils.FetchConfig(endpoint + ".well-known/openid-configuration")
	if err != nil {
		return fmt.Errorf("fetching OpenID configuration failed: %w", err)
	}

	sortedKeys := make([]string, 0, len(openIdConfig))
	for k := range openIdConfig {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, k := range sortedKeys {
		v := openIdConfig[k]

		// All OIDC keys are prefixed with oauth2_ to namespace them.
		targetKey := "oauth2_" + k
		valStr := utils.ReflectValue(v)
		section.Key(targetKey).SetValue(valStr)
	}

	// 7. Add timestamp
	section.NewKey(keys.UpdatedEnvKey, time.Now().UTC().Format(time.RFC3339))

	// 8. Add ini_source
	section.NewKey(keys.IniSource, "well-known")

	// Restore the credentials kept in step 3
	for name, value := range credentials {
		section.Key(name).SetValue(value)
	}

	// 9. Set default as default environment if not already set
	defaultSection := cfg.Section("DEFAULT")
	if defaultSection.HasKey(keys.CurrentEnvironment) {
		defaultSection.DeleteKey(keys.CurrentEnvironment)
	}
	defaultSection.NewKey(keys.CurrentEnvironment, env)

	if err := utils.SaveIni(cfg); err != nil {
		return err
	}

	log.Printf("'%v' registered.\n", env)
	return nil
}

// credentialValues returns the credentials stored in an environment section:
// every key named in credentials_list plus the fixed token, basic-auth and S3 keys.
func credentialValues(section *ini.Section) map[string]string {
	// HasKey first: Key() would create a missing key.
	var listed []string
	if section.HasKey(keys.CredentialsList) {
		listed = utils.SplitCSV(section.Key(keys.CredentialsList).String())
	}
	names := append(listed,
		keys.CredentialsList,
		keys.DhCoreAccessToken, keys.DhCoreRefreshToken, keys.DhCoreIdToken, keys.DhCoreExpiresAt,
		keys.DhCoreUser, keys.DhCorePassword,
		keys.AwsAccessKeyId, keys.AwsSecretAccessKey, keys.AwsSessionToken,
	)

	credentials := map[string]string{}
	for _, name := range names {
		if section.HasKey(name) {
			credentials[name] = section.Key(name).String()
		}
	}
	return credentials
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"dhcli/keys"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/config"
	"github.com/spf13/viper"
)

// CoreSDKConfig builds the SDK configuration for core API calls from the
// active environment loaded into Viper.
func CoreSDKConfig() config.Config {
	return config.Config{
		Core: config.CoreConfig{
			BaseURL:     viper.GetString(keys.DhCoreEndpoint),
			APIVersion:  viper.GetString(keys.DhCoreApiVersion),
			AccessToken: viper.GetString(keys.DhCoreAccessToken),
		},
		HTTPClient: GetDebugHTTPClient(),
	}
}

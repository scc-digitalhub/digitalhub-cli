// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"

// withKey returns spec with key set to value, creating it when nil.
func withKey(spec models.Spec, key string, value any) models.Spec {
	if spec == nil {
		spec = models.Spec{}
	}
	spec[key] = value
	return spec
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package pkg

// Version returns the version injected at build time, or "dev" for a build without one.
func Version() string {
	if version == "" {
		return "dev"
	}
	return version
}

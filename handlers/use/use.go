// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package use is `dhcli use`: make an environment the default one.
package use

import (
	"fmt"
	"io"

	"dhcli/handlers/utils"
)

// Run makes env the default environment.
func Run(w io.Writer, env string) error {
	cfg := utils.LoadIni(false)
	if !cfg.HasSection(env) {
		return fmt.Errorf("environment %q does not exist: see dhcli list-env", env)
	}
	cfg.Section("DEFAULT").Key("current_environment").SetValue(env)
	utils.SaveIni(cfg)
	_, err := fmt.Fprintf(w, "Switched default to '%s'.\n", env)
	return err
}

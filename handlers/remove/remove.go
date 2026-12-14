// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package remove is `dhcli remove`: remove an environment.
package remove

import (
	"fmt"
	"io"

	"dhcli/handlers/utils"
)

// Run removes the environment env, and unsets it as the default.
func Run(w io.Writer, env string) error {
	cfg, err := utils.LoadIni(false)
	if err != nil {
		return err
	}
	if !cfg.HasSection(env) {
		return fmt.Errorf("environment %q does not exist: see dhcli list-env", env)
	}
	cfg.DeleteSection(env)
	defaults := cfg.Section("DEFAULT")
	if defaults.Key("current_environment").String() == env {
		defaults.DeleteKey("current_environment")
	}
	if err := utils.SaveIni(cfg); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "'%s' has been removed.\n", env)
	return err
}

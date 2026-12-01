// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package environment

import (
	"fmt"
	"log"

	"dhcli/handlers/utils"
)

func UseHandler(env string) error {
	environmentName := env
	cfg, err := utils.LoadIni(false)
	if err != nil {
		return err
	}
	if !cfg.HasSection(environmentName) {
		return fmt.Errorf("specified environment %q does not exist", environmentName)
	}

	defaultSection := cfg.Section("DEFAULT")
	defaultSection.Key("current_environment").SetValue(environmentName)

	if err := utils.SaveIni(cfg); err != nil {
		return err
	}
	log.Printf("Switched default to '%v'.\n", environmentName)
	return nil
}

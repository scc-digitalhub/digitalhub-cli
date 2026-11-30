// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package environment

import (
	"log"

	"dhcli/handlers/utils"
)

func RemoveHandler(env string) error {
	sectionName := env

	cfg, err := utils.LoadIni(false)
	if err != nil {
		return err
	}
	if !cfg.HasSection(sectionName) {
		// Nothing to remove: not an error.
		log.Printf("Specified environment does not exist.\n")
		return nil
	}

	cfg.DeleteSection(sectionName)

	defaultSection := cfg.Section("DEFAULT")
	if defaultSection.Key("current_environment").String() == sectionName {
		defaultSection.DeleteKey("current_environment")
	}

	if err := utils.SaveIni(cfg); err != nil {
		return err
	}
	log.Printf("'%v' has been removed.\n", sectionName)
	return nil
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package listenv is `dhcli list-env`: list the environments.
package listenv

import (
	"fmt"
	"io"
	"strings"

	"dhcli/handlers/utils"
)

// Run prints the current environment and the available ones.
func Run(w io.Writer) error {
	cfg, err := utils.LoadIni(true)
	if err != nil {
		return err
	}
	if current := cfg.Section("DEFAULT").Key("current_environment").String(); current != "" {
		fmt.Fprintf(w, "Current environment: %s\n", current)
	}
	var names []string
	for _, name := range cfg.SectionStrings() {
		if name != "DEFAULT" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		_, err := fmt.Fprintln(w, "No environments available.")
		return err
	}
	_, err = fmt.Fprintf(w, "Available environments: %s\n", strings.Join(names, ", "))
	return err
}

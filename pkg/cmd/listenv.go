// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/environment"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

var listEnvCmd = &cobra.Command{
	Use:   "list-env",
	Short: "List available environments",
	RunE: func(cmd *cobra.Command, args []string) error {
		return environment.ListEnvHandler()
	},
}

func init() {
	pkg.RegisterCommand(listEnvCmd)
}

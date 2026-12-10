// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/remove"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	pkg.RegisterCommand(&cobra.Command{
		Use:   "remove <environment>",
		Short: "Remove an environment",
		Args:  cobra.ExactArgs(1),
		RunE:  func(cmd *cobra.Command, args []string) error { return remove.Run(cmd.OutOrStdout(), args[0]) },
	})
}

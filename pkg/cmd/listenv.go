// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/listenv"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	pkg.RegisterCommand(&cobra.Command{
		Use:   "list-env",
		Short: "List the environments",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return listenv.Run(cmd.OutOrStdout()) },
	})
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/adapter"
	"dhcli/pkg"
	"dhcli/pkg/flags"

	"dhcli/handlers/utils"

	"github.com/spf13/cobra"
)

var stopCmd = func() *cobra.Command {
	projectFlag := flags.NewStringFlag("project", "p", "Mandatory", "")

	cmd := &cobra.Command{
		Use:   "stop <id>",
		Short: "Stop a run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project := utils.ResolveProject(*projectFlag.Value)
			return adapter.StopHandler(
				pkg.Environment,
				project,
				args[0],
			)
		},
	}

	flags.AddFlag(cmd, &projectFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(stopCmd)
}

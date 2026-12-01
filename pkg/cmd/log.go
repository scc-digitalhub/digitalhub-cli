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

var logCmd = func() *cobra.Command {
	projectFlag := flags.NewStringFlag("project", "p", "Mandatory", "")
	containerFlag := flags.NewStringFlag("container", "c", "Container ID", "")
	followFlag := flags.NewBoolFlag("follow", "f", "Attach console and continue to refresh logs", false)

	cmd := &cobra.Command{
		Use:   "log <id>",
		Short: "Read logs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project := utils.ResolveProject(*projectFlag.Value)
			return adapter.LogHandler(
				pkg.Environment,
				project,
				*containerFlag.Value,
				*followFlag.Value,
				args[0],
			)
		},
	}

	flags.AddFlag(cmd, &projectFlag)
	flags.AddFlag(cmd, &containerFlag)
	flags.AddFlag(cmd, &followFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(logCmd)
}

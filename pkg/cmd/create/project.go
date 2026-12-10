// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package create

import (
	"dhcli/entities/project"
	"dhcli/environment"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

func init() { register(projectCmd) }

func projectCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "project [name]",
		Aliases: []string{"projects"},
		Short:   "Create a project",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				o.Name = args[0]
			}
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return project.Create(cmd.Context(), env, cmd.OutOrStdout(), o)
		},
	}
	bindFlags(cmd, &o, false)
	return cmd
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"dhcli/entities/project"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(projectCmd) }

func projectCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "project",
		Aliases: []string{"projects"},
		Short:   "List projects",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return project.List(cmd.Context(), env, cmd.OutOrStdout(), o)
		},
	}
	bindFlags(cmd, &o, false, false)
	return cmd
}

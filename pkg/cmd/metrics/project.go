// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"dhcli/entities/project"
	"dhcli/environment"

	handler "dhcli/handlers/metrics"

	"github.com/spf13/cobra"
)

func init() { register(projectCmd) }

func projectCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "project [name]",
		Aliases: []string{"projects"},
		Short:   "Print the resources a project uses (default $PROJECT_NAME)",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			name := ""
			if len(args) > 0 {
				name = args[0]
			}
			return project.Metrics(cmd.Context(), env, cmd.OutOrStdout(), name, o)
		},
	}
	bindFlags(cmd, &o, false)
	return cmd
}

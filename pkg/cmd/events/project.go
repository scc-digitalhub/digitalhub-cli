// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"dhcli/entities/project"
	"dhcli/environment"

	handler "dhcli/handlers/events"

	"github.com/spf13/cobra"
)

func init() { register(projectCmd) }

func projectCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "project [id]",
		Aliases: []string{"projects"},
		Short:   "Stream the changes of projects, or of one project",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return project.Events(cmd.Context(), env, cmd.OutOrStdout(), cmd.ErrOrStderr(), arg(args), o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

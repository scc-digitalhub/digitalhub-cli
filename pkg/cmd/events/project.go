// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"errors"
	"os"

	"dhcli/entities/project"
	"dhcli/environment"

	handler "dhcli/handlers/events"

	"github.com/spf13/cobra"
)

func init() { register(projectCmd) }

func projectCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "project [name]",
		Aliases: []string{"projects"},
		Short:   "Stream the changes of a project (default $PROJECT_NAME)",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := arg(args)
			if name == "" {
				name = os.Getenv(environment.ProjectVariable)
			}
			if name == "" {
				return errors.New("no project given: pass its name or set $" + environment.ProjectVariable)
			}
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return project.Events(cmd.Context(), env, cmd.OutOrStdout(), cmd.ErrOrStderr(), name, o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

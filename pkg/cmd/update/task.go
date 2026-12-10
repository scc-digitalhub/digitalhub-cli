// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package update

import (
	"dhcli/entities/task"
	"dhcli/environment"

	handler "dhcli/handlers/update"

	"github.com/spf13/cobra"
)

func init() { register(taskCmd) }

func taskCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "task <id>",
		Aliases: []string{"tasks"},
		Short:   "Replace a task with the whole object of a file",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return task.Update(cmd.Context(), env, cmd.OutOrStdout(), args[0], o)
		},
	}
	bindFlags(cmd, &o, true)
	return cmd
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"dhcli/entities/task"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(taskCmd) }

func taskCmd() *cobra.Command {
	var o handler.Options
	var filter task.ListFilter
	cmd := &cobra.Command{
		Use:     "task",
		Aliases: []string{"tasks"},
		Short:   "List tasks",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return task.List(cmd.Context(), env, cmd.OutOrStdout(), o, filter)
		},
	}
	bindFlags(cmd, &o, true, false)
	cmd.Flags().StringVar(&filter.Function, "function", "", "filter by function key")
	cmd.Flags().StringVar(&filter.Workflow, "workflow", "", "filter by workflow key")
	return cmd
}

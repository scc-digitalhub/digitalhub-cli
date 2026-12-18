// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"dhcli/entities/trigger"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(triggerCmd) }

func triggerCmd() *cobra.Command {
	var o handler.Options
	var filter trigger.ListFilter
	cmd := &cobra.Command{
		Use:     "trigger",
		Aliases: []string{"triggers"},
		Short:   "List triggers",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return trigger.List(cmd.Context(), env, cmd.OutOrStdout(), o, filter)
		},
	}
	bindFlags(cmd, &o, true, false)
	cmd.Flags().StringVar(&filter.Task, "task", "", "filter by task key")
	cmd.Flags().StringVar(&filter.Function, "function", "", "filter by function key")
	cmd.Flags().StringVar(&filter.Workflow, "workflow", "", "filter by workflow key")
	return cmd
}

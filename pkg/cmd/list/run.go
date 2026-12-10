// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"dhcli/entities/run"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(runCmd) }

func runCmd() *cobra.Command {
	var o handler.Options
	var filter run.ListFilter
	cmd := &cobra.Command{
		Use:     "run",
		Aliases: []string{"runs"},
		Short:   "List runs",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.List(cmd.Context(), env, cmd.OutOrStdout(), o, filter)
		},
	}
	bindFlags(cmd, &o, true, false)
	cmd.Flags().StringVar(&filter.Task, "task", "", "filter by task key")
	cmd.Flags().StringVar(&filter.Function, "function", "", "filter by function key")
	cmd.Flags().StringVar(&filter.Workflow, "workflow", "", "filter by workflow key")
	cmd.Flags().StringVar(&filter.Action, "action", "", "filter by action, e.g. build, job, serve")
	return cmd
}

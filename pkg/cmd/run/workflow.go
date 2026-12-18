// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"dhcli/entities/workflow"
	"dhcli/environment"

	handler "dhcli/handlers/run"

	"github.com/spf13/cobra"
)

func init() { register(workflowCmd) }

func workflowCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "workflow [id]",
		Aliases: []string{"workflows"},
		Short:   "Run a task of a workflow, by id or the latest version by name",
		Example: "  dhcli run workflow -n my-workflow -t pipeline -f run.yaml",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return workflow.Run(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true)
	return cmd
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"dhcli/entities/workflow"
	"dhcli/environment"

	handler "dhcli/handlers/delete"

	"github.com/spf13/cobra"
)

func init() { register(workflowCmd) }

func workflowCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "workflow [id]",
		Aliases: []string{"workflows"},
		Short:   "Delete a workflow by id, or every version with a name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return workflow.Delete(cmd.Context(), env, cmd.InOrStdin(), cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, true)
	return cmd
}

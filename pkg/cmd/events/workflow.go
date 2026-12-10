// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"os"

	"dhcli/entities/workflow"
	"dhcli/environment"

	handler "dhcli/handlers/events"

	"github.com/spf13/cobra"
)

func init() { register(workflowCmd) }

func workflowCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "workflow [id]",
		Aliases: []string{"workflows"},
		Short:   "Stream the changes of workflows, or of one workflow",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return workflow.Events(cmd.Context(), env, cmd.OutOrStdout(), cmd.ErrOrStderr(), arg(args), o)
		},
	}
	cmd.Flags().StringVarP(&o.Project, "project", "p", os.Getenv(environment.ProjectVariable), "keep only the events of this project (default $PROJECT_NAME)")
	bindFlags(cmd, &o)
	return cmd
}

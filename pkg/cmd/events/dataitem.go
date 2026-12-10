// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"os"

	"dhcli/entities/dataitem"
	"dhcli/environment"

	handler "dhcli/handlers/events"

	"github.com/spf13/cobra"
)

func init() { register(dataitemCmd) }

func dataitemCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "dataitem [id]",
		Aliases: []string{"dataitems"},
		Short:   "Stream the changes of data items, or of one data item",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return dataitem.Events(cmd.Context(), env, cmd.OutOrStdout(), cmd.ErrOrStderr(), arg(args), o)
		},
	}
	cmd.Flags().StringVarP(&o.Project, "project", "p", os.Getenv(environment.ProjectVariable), "keep only the events of this project (default $PROJECT_NAME)")
	bindFlags(cmd, &o)
	return cmd
}

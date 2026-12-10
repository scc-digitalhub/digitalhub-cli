// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package create

import (
	"dhcli/entities/trigger"
	"dhcli/environment"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

func init() { register(triggerCmd) }

func triggerCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "trigger",
		Aliases: []string{"triggers"},
		Short:   "Create a trigger",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return trigger.Create(cmd.Context(), env, cmd.OutOrStdout(), o)
		},
	}
	bindFlags(cmd, &o, true)
	return cmd
}

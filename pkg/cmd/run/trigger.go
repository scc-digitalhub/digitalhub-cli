// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"dhcli/entities/trigger"
	"dhcli/environment"

	handler "dhcli/handlers/run"

	"github.com/spf13/cobra"
)

func init() { register(triggerCmd) }

func triggerCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "trigger [id]",
		Aliases: []string{"triggers"},
		Short:   "Start a trigger, by id or the latest version by name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return trigger.Run(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, false)
	return cmd
}

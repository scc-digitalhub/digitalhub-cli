// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"dhcli/entities/function"
	"dhcli/environment"

	handler "dhcli/handlers/delete"

	"github.com/spf13/cobra"
)

func init() { register(functionCmd) }

func functionCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "function [id]",
		Aliases: []string{"functions"},
		Short:   "Delete a function by id, or every version with a name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return function.Delete(cmd.Context(), env, cmd.InOrStdin(), cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, true)
	return cmd
}

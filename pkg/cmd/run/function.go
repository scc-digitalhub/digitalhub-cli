// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"dhcli/entities/function"
	"dhcli/environment"
	"dhcli/pkg/cmd/wait"

	handler "dhcli/handlers/run"

	"github.com/spf13/cobra"
)

func init() { register(functionCmd) }

func functionCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "function [id]",
		Aliases: []string{"functions"},
		Short:   "Run a task of a function, by id or the latest version by name",
		Example: "  dhcli run function -n my-function -t job -f run.yaml",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			if err := wait.Prepare(cmd, &o); err != nil {
				return err
			}
			return function.Run(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true)
	return cmd
}

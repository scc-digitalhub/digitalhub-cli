// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package get

import (
	"dhcli/entities/run"
	"dhcli/environment"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

func init() { register(runCmd) }

func runCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "run <id>",
		Aliases: []string{"runs"},
		Short:   "Print a run by id",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Get(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, false, handler.Relationships, handler.Metrics, handler.ResourceMetrics, handler.Extensions, handler.Labels)
	return cmd
}

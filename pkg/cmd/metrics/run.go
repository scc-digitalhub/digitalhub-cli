// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"dhcli/entities/run"
	"dhcli/environment"

	handler "dhcli/handlers/metrics"

	"github.com/spf13/cobra"
)

func init() { register(runCmd) }

func runCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "run <id>",
		Aliases: []string{"runs"},
		Short:   "Print the resources a run uses",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Metrics(cmd.Context(), env, cmd.OutOrStdout(), args[0], o)
		},
	}
	bindFlags(cmd, &o, true)
	return cmd
}

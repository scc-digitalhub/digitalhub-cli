// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"dhcli/entities/artifact"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(artifactCmd) }

func artifactCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "artifact",
		Aliases: []string{"artifacts"},
		Short:   "List artifacts",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return artifact.List(cmd.Context(), env, cmd.OutOrStdout(), o)
		},
	}
	bindFlags(cmd, &o, true, true)
	return cmd
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package create

import (
	"dhcli/entities/artifact"
	"dhcli/environment"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

func init() { register(artifactCmd) }

func artifactCmd() *cobra.Command {
	var o handler.Options
	var path string
	var ready bool
	cmd := &cobra.Command{
		Use:     "artifact",
		Aliases: []string{"artifacts"},
		Short:   "Create an artifact",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return artifact.Create(cmd.Context(), env, cmd.OutOrStdout(), o, path, ready)
		},
	}
	bindFlags(cmd, &o, true)
	cmd.Flags().StringVar(&path, "path", "", "location of the files (spec.path); without it Core assigns one on upload")
	cmd.Flags().BoolVar(&ready, "ready", false, "create it READY, for data already at its spec.path: nothing to upload")
	return cmd
}

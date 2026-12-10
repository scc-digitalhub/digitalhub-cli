// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package download

import (
	"dhcli/entities/artifact"
	"dhcli/environment"

	handler "dhcli/handlers/download"

	"github.com/spf13/cobra"
)

func init() { register(artifactCmd) }

func artifactCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "artifact [id]",
		Aliases: []string{"artifacts"},
		Short:   "Download the files of an artifact, by id or the latest version by name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			withProgress(cmd, &o)
			return artifact.Download(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

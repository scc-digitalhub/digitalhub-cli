// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package upload

import (
	"fmt"

	"dhcli/entities/artifact"
	"dhcli/environment"

	handler "dhcli/handlers/upload"

	"github.com/spf13/cobra"
)

func init() { register(artifactCmd) }

func artifactCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "artifact [id]",
		Aliases: []string{"artifacts"},
		Short:   "Upload files into an artifact, or a new one",
		Long:    fmt.Sprintf(long, "artifact"),
		Example: "  dhcli upload artifact -n my-artifact -f data/\n  dhcli upload artifact <id> -f more/ --add",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			withProgress(cmd, &o)
			return artifact.Upload(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

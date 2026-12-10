// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package download

import (
	"dhcli/entities/model"
	"dhcli/environment"

	handler "dhcli/handlers/download"

	"github.com/spf13/cobra"
)

func init() { register(modelCmd) }

func modelCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "model [id]",
		Aliases: []string{"models"},
		Short:   "Download the files of a model, by id or the latest version by name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			withProgress(cmd, &o)
			return model.Download(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

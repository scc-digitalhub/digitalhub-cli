// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package get

import (
	"dhcli/entities/model"
	"dhcli/environment"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

func init() { register(modelCmd) }

func modelCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "model [id]",
		Aliases: []string{"models"},
		Short:   "Print a model by id, or its latest version by name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return model.Get(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, true, handler.Relationships, handler.Metrics, handler.Extensions, handler.FilesInfo, handler.Labels)
	return cmd
}

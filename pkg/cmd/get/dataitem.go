// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package get

import (
	"dhcli/entities/dataitem"
	"dhcli/environment"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

func init() { register(dataitemCmd) }

func dataitemCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "dataitem [id]",
		Aliases: []string{"dataitems"},
		Short:   "Print a data item by id, or its latest version by name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return dataitem.Get(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, true, handler.Relationships, handler.Extensions, handler.FilesInfo, handler.Labels)
	return cmd
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package create

import (
	"dhcli/entities/dataitem"
	"dhcli/environment"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

func init() { register(dataitemCmd) }

func dataitemCmd() *cobra.Command {
	var o handler.Options
	var path string
	cmd := &cobra.Command{
		Use:     "dataitem",
		Aliases: []string{"dataitems"},
		Short:   "Create a data item",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return dataitem.Create(cmd.Context(), env, cmd.OutOrStdout(), o, path)
		},
	}
	bindFlags(cmd, &o, true)
	cmd.Flags().StringVar(&path, "path", "", "location of the files (spec.path); without it Core assigns one on upload")
	return cmd
}

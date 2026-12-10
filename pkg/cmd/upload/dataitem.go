// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package upload

import (
	"fmt"

	"dhcli/entities/dataitem"
	"dhcli/environment"

	handler "dhcli/handlers/upload"

	"github.com/spf13/cobra"
)

func init() { register(dataitemCmd) }

func dataitemCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "dataitem [id]",
		Aliases: []string{"dataitems"},
		Short:   "Upload files into a dataitem, or a new one",
		Long:    fmt.Sprintf(long, "dataitem"),
		Example: "  dhcli upload dataitem -n my-dataitem -f data/\n  dhcli upload dataitem <id> -f more/ --add",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			withProgress(cmd, &o)
			return dataitem.Upload(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

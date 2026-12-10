// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package upload

import (
	"fmt"

	"dhcli/entities/model"
	"dhcli/environment"

	handler "dhcli/handlers/upload"

	"github.com/spf13/cobra"
)

func init() { register(modelCmd) }

func modelCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "model [id]",
		Aliases: []string{"models"},
		Short:   "Upload files into a model, or a new one",
		Long:    fmt.Sprintf(long, "model"),
		Example: "  dhcli upload model -n my-model -f data/\n  dhcli upload model <id> -f more/ --add",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			withProgress(cmd, &o)
			return model.Upload(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o)
	return cmd
}

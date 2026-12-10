// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"dhcli/entities/extension"
	"dhcli/environment"

	handler "dhcli/handlers/delete"

	"github.com/spf13/cobra"
)

func init() { register(extensionCmd) }

func extensionCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "extension <id>",
		Aliases: []string{"extensions"},
		Short:   "Delete an extension by id",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return extension.Delete(cmd.Context(), env, cmd.InOrStdin(), cmd.OutOrStdout(), args[0], o)
		},
	}
	bindFlags(cmd, &o, true, false)
	return cmd
}

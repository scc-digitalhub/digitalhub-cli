// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"strings"

	"dhcli/entities/extension"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(extensionCmd) }

func extensionCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "extension <parent> <parent-id>",
		Aliases: []string{"extensions"},
		Short:   "List the extensions of a project or of an entity",
		Long:    "List the extensions of a project or of an entity: " + strings.Join(extension.Parents(), ", ") + ".",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return extension.List(cmd.Context(), env, cmd.OutOrStdout(), args[0], args[1], o)
		},
	}
	bindFlags(cmd, &o, true, false)
	return cmd
}

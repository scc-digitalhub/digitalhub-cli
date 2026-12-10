// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package update

import (
	"dhcli/entities/extension"
	"dhcli/environment"

	handler "dhcli/handlers/update"

	"github.com/spf13/cobra"
)

func init() { register(extensionCmd) }

func extensionCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "extension <id>",
		Aliases: []string{"extensions"},
		Short:   "Replace an extension with the one in a file",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return extension.Update(cmd.Context(), env, cmd.OutOrStdout(), args[0], o)
		},
	}
	bindFlags(cmd, &o, true)
	// Core replaces extensions whole: there is no spec to force
	_ = cmd.Flags().MarkHidden("force")
	return cmd
}

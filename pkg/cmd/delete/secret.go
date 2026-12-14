// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"dhcli/entities/secret"
	"dhcli/environment"

	handler "dhcli/handlers/delete"

	"github.com/spf13/cobra"
)

func init() { register(secretCmd) }

func secretCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "secret [id]",
		Aliases: []string{"secrets"},
		Short:   "Delete a secret and its value, by id or name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return secret.Delete(cmd.Context(), env, cmd.InOrStdin(), cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, false)
	cmd.Flags().StringVarP(&o.Name, "name", "n", "", "delete the secret with this name, instead of an id")
	return cmd
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package get

import (
	"dhcli/entities/secret"
	"dhcli/environment"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

func init() { register(secretCmd) }

func secretCmd() *cobra.Command {
	var o handler.Options
	var showValue bool
	cmd := &cobra.Command{
		Use:     "secret [name|id]",
		Aliases: []string{"secrets"},
		Short:   "Print a secret by name or id, without its value unless asked",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return secret.Get(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o, showValue)
		},
	}
	bindFlags(cmd, &o, true, false)
	cmd.Flags().StringVarP(&o.Name, "name", "n", "", "get the secret with this name (same as the argument)")
	cmd.Flags().BoolVar(&showValue, "show-value", false, "also print the value")
	return cmd
}

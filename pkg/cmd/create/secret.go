// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package create

import (
	"dhcli/entities/secret"
	"dhcli/environment"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

func init() { register(secretCmd) }

func secretCmd() *cobra.Command {
	var o handler.Options
	var v secret.Value
	cmd := &cobra.Command{
		Use:     "secret [name]",
		Aliases: []string{"secrets"},
		Short:   "Create a secret, with its value",
		Example: `  dhcli create secret db-password --from-file ./password.txt
  echo "$TOKEN" | dhcli create secret api-token --value-stdin`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				o.Name = args[0]
			}
			v.LiteralSet = cmd.Flags().Changed("value")
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return secret.Create(cmd.Context(), env, cmd.InOrStdin(), cmd.OutOrStdout(), o, v)
		},
	}
	bindFlags(cmd, &o, true)
	bindValueFlags(cmd, &v)
	return cmd
}

// bindValueFlags adds the flags that give the value of a secret, at most one.
func bindValueFlags(cmd *cobra.Command, v *secret.Value) {
	f := cmd.Flags()
	f.StringVar(&v.Literal, "value", "", "the value; shell history and other users of the machine can see it: prefer --from-file or --value-stdin")
	f.StringVar(&v.File, "from-file", "", "read the value from a file, as it is")
	f.BoolVar(&v.Stdin, "value-stdin", false, "read the value from standard input, without the trailing newline")
	cmd.MarkFlagsMutuallyExclusive("value", "from-file", "value-stdin")
}

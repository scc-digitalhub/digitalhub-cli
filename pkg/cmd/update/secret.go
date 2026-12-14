// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package update

import (
	"dhcli/entities/secret"
	"dhcli/environment"
	"dhcli/output"

	handler "dhcli/handlers/update"

	"github.com/spf13/cobra"
)

func init() { register(secretCmd) }

func secretCmd() *cobra.Command {
	var o handler.Options
	var v secret.Value
	var name string
	cmd := &cobra.Command{
		Use:     "secret [name|id]",
		Aliases: []string{"secrets"},
		Short:   "Replace a secret with the object of a file, set its value, or both",
		Long: `Replace a secret with the object of a file, set its value, or both.

Core keeps the spec of a secret: a file changes only its metadata.`,
		Example: `  dhcli update secret db-password --from-file ./password.txt`,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v.LiteralSet = cmd.Flags().Changed("value")
			env, err := environment.Load()
			if err != nil {
				return err
			}
			id := ""
			if len(args) > 0 {
				id = args[0]
			}
			return secret.Update(cmd.Context(), env, cmd.InOrStdin(), cmd.OutOrStdout(), id, name, o, v)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&name, "name", "n", "", "update the secret with this name (same as the argument)")
	f.StringVarP(&o.File, "file", "f", "", "YAML or JSON file with the whole object")
	f.StringVar(&v.Literal, "value", "", "the new value; shell history and other users of the machine can see it: prefer --from-file or --value-stdin")
	f.StringVar(&v.File, "from-file", "", "read the new value from a file, as it is")
	f.BoolVar(&v.Stdin, "value-stdin", false, "read the new value from standard input, without the trailing newline")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	cmd.MarkFlagsMutuallyExclusive("value", "from-file", "value-stdin")
	return cmd
}

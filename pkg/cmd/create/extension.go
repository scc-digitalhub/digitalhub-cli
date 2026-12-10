// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package create

import (
	"strings"

	"dhcli/entities/extension"
	"dhcli/environment"
	"dhcli/output"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

func init() { register(extensionCmd) }

func extensionCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "extension <parent> <parent-id>",
		Aliases: []string{"extensions"},
		Short:   "Create an extension of a project or of an entity",
		Long:    "Create an extension of a project or of an entity: " + strings.Join(extension.Parents(), ", ") + ".",
		Example: "  dhcli create extension artifact <id> -f extension.yaml\n  dhcli create extension project my-project -n notes -k note",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return extension.Create(cmd.Context(), env, cmd.OutOrStdout(), args[0], args[1], o)
		},
	}
	// extensions have no metadata: no --description, no --labels
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project of the parent (default $PROJECT_NAME)")
	f.StringVarP(&o.File, "file", "f", "", "YAML or JSON definition; the flags below override its fields")
	f.StringVarP(&o.Name, "name", "n", "", "name")
	f.StringVarP(&o.Kind, "kind", "k", "", "kind")
	f.BoolVarP(&o.ResetID, "reset-id", "r", false, "remove the id of the file, so that Core assigns a new one")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	return cmd
}

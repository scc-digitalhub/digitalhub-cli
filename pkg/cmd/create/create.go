// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package create is `dhcli create`: one subcommand per entity, each in its own file, which
// registers itself here.
package create

import (
	"dhcli/entities"
	"dhcli/output"

	handler "dhcli/handlers/create"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli create` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <entity>",
		Short: "Create an entity from a file or from flags",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every create command takes, and -p when the entity cmd is named after is
// inside a project.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	f := cmd.Flags()
	if entities.Must(cmd.Name()).Scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	f.StringVarP(&o.File, "file", "f", "", "YAML or JSON definition; the flags below override its fields")
	f.StringVarP(&o.Name, "name", "n", "", "name")
	f.StringVarP(&o.Kind, "kind", "k", "", "kind")
	f.StringVar(&o.Description, "description", "", "description (metadata.description)")
	f.StringSliceVar(&o.Labels, "labels", nil, "comma-separated labels (metadata.labels)")
	f.BoolVarP(&o.ResetID, "reset-id", "r", false, "remove the id of the file, so that Core assigns a new one")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

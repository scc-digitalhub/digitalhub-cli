// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package list is `dhcli list`: one subcommand per entity, each in its own file, which registers
// itself here.
package list

import (
	"dhcli/entities"
	"dhcli/output"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli list` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <entity>",
		Short: "List entities",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every list command takes, and the ones the entity cmd is named after
// allows: -p inside a project, --name for all versions when Core keeps them.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	e := entities.Must(cmd.Name())
	f := cmd.Flags()
	if e.Scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	if e.Versions {
		f.StringVarP(&o.Name, "name", "n", "", "list every version with this name")
	} else {
		f.StringVarP(&o.Name, "name", "n", "", "filter by name")
	}
	f.StringVarP(&o.Kind, "kind", "k", "", "filter by kind")
	f.StringVarP(&o.State, "state", "s", "", "filter by state")
	f.IntVar(&o.Limit, "limit", 0, "list only the entities updated last, as many as this, the last first (default: all, oldest update first)")
	f.IntVar(&o.Skip, "page", 0, "with --limit: which group of that many entities to list, from 0")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

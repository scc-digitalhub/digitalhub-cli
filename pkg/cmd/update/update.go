// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package update is `dhcli update`: one subcommand per entity, each in its own file, which
// registers itself here.
package update

import (
	"dhcli/entities"
	"dhcli/output"

	handler "dhcli/handlers/update"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli update` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <entity>",
		Short: "Replace an entity with the whole object of a file",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every update command takes, and -p when the entity cmd is named after is
// inside a project.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	f := cmd.Flags()
	if entities.Must(cmd.Name()).Scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	f.StringVarP(&o.File, "file", "f", "", "YAML or JSON file with the whole object (required)")
	f.BoolVar(&o.Force, "force", false, "also replace the spec; requires the owner or an admin")
	f.BoolVar(&o.KeepStatus, "keep-status", false, "keep the stored status, whatever the file says")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	_ = cmd.MarkFlagRequired("file")
}

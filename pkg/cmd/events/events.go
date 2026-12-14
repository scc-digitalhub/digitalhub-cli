// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package events is `dhcli events`: one subcommand per entity, each in its own file, which
// registers itself here.
package events

import (
	"dhcli/output"

	handler "dhcli/handlers/events"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli events` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events <entity>",
		Short: "Stream the changes of entities, as Core notifies them",
		Long: `Connect to Core's notifications and print every change of the entities of a type in a
project, or of one entity when its id is given, until interrupted (Ctrl+C). Core notifies each
project on its own channels, and only to users who can access the project.`,
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every events command takes.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	cmd.Flags().StringVarP(&o.Name, "name", "n", "", "keep only the events of entities with this name")
	cmd.Flags().StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

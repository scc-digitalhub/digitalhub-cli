// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package delete is `dhcli delete`: one subcommand per entity, each in its own file, which
// registers itself here.
package delete

import (
	"dhcli/entities"
	handler "dhcli/handlers/delete"
	"dhcli/output"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli delete` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <entity>",
		Short: "Delete an entity",
		Long: `Delete an entity.

Core deletes in the background: the entity moves to DELETING while what it owns (children,
files, logs, metrics) is removed, then it is gone, or it moves to ERROR when that fails.
By default the command waits for the outcome, failing when the entity ends in ERROR or
--timeout expires; Ctrl-C stops waiting, not the deletion. With --wait=false it returns
once the deletion has started.`,
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every delete command takes, and the ones the entity cmd is named after
// allows: -p inside a project, --name when Core keeps versions.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	e := entities.Must(cmd.Name())
	f := cmd.Flags()
	if e.Scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	if e.Versions {
		f.StringVarP(&o.Name, "name", "n", "", "delete every version with this name, instead of an id")
	}
	f.BoolVarP(&o.Yes, "yes", "y", false, "do not ask for confirmation")
	f.BoolVar(&o.Wait, "wait", true, "wait until Core has removed the entity and what it owns, or failed to; false returns once the deletion has started")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	f.DurationVar(&o.Timeout, "timeout", 0, "how long to wait before giving up; the deletion continues (default: until interrupted)")
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

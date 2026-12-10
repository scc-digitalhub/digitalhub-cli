// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package delete is `dhcli delete`: one subcommand per entity, each in its own file, which
// registers itself here.
package delete

import (
	handler "dhcli/handlers/delete"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli delete` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <entity>",
		Short: "Delete an entity",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every delete command takes; scoped adds -p, versioned adds --name.
func bindFlags(cmd *cobra.Command, o *handler.Options, scoped, versioned bool) {
	f := cmd.Flags()
	if scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	if versioned {
		f.StringVarP(&o.Name, "name", "n", "", "delete every version with this name, instead of an id")
	}
	f.BoolVarP(&o.Yes, "yes", "y", false, "do not ask for confirmation")
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

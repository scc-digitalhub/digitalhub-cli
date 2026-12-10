// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package get is `dhcli get`: one subcommand per entity, each in its own file, which registers
// itself here.
package get

import (
	"dhcli/output"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli get` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <entity>",
		Short: "Print an entity",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every get command takes; scoped adds -p, versioned adds --name.
func bindFlags(cmd *cobra.Command, o *handler.Options, scoped, versioned bool) {
	f := cmd.Flags()
	if scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	if versioned {
		f.StringVarP(&o.Name, "name", "n", "", "get the latest version with this name, instead of an id")
	}
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

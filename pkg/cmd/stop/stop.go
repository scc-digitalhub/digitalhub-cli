// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package stop is `dhcli stop`: stop a run, and one subcommand per other entity with a stop
// action, each in its own file, which registers itself here.
package stop

import (
	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/output"

	handler "dhcli/handlers/stop"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli stop`, which stops a run, with every registered subcommand.
func Command() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:   "stop <id>",
		Short: "Stop a run, or with a subcommand a trigger",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Stop(cmd.Context(), env, cmd.OutOrStdout(), args[0], o)
		},
	}
	bindFlags(cmd, &o, false)
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every stop command takes; versioned adds -n.
func bindFlags(cmd *cobra.Command, o *handler.Options, versioned bool) {
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	if versioned {
		f.StringVarP(&o.Name, "name", "n", "", "stop the latest version with this name, instead of an id")
	}
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

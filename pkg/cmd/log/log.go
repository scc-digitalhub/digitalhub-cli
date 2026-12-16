// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package log is `dhcli log`: print the log of a run.
package log

import (
	"dhcli/entities/run"
	"dhcli/environment"

	handler "dhcli/handlers/log"

	"github.com/spf13/cobra"
)

// Command builds `dhcli log`.
func Command() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:   "log <id>",
		Short: "Print the log of a run",
		Long: `Print the log of a run, one container at a time: -c chooses it, by default the one
running the function's code; the containers are listed on stderr.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Log(cmd.Context(), env, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&o.Container, "container", "c", "", "container whose log to print (default: the one running the function's code)")
	f.IntVar(&o.Tail, "tail", 0, "print only the last lines, as many as this (default: all)")
	f.BoolVarP(&o.Follow, "follow", "f", false, "keep printing what is new, until interrupted")
	f.DurationVar(&o.Interval, "interval", handler.DefaultInterval, "with --follow, how often to read the log")
	return cmd
}

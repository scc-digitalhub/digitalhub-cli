// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package metrics is `dhcli metrics`: the resources the instance uses, and one subcommand per
// entity with resource metrics, each in its own file, which registers itself here.
package metrics

import (
	"dhcli/environment"
	"dhcli/output"

	handler "dhcli/handlers/metrics"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli metrics`, for the whole instance, with every registered subcommand.
func Command() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:   "metrics [entity]",
		Short: "Print the resources the instance, a project or a run uses",
		Long:  "Print the resources the whole instance uses, or with a subcommand those of a project or a run.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			svc := resourcemetrics.New(env.Core(), "")
			return handler.Run(cmd.Context(), cmd.OutOrStdout(), svc, "Instance: "+env.Name(), "", o)
		},
	}
	bindFlags(cmd, &o, false)
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every metrics command takes; scoped adds -p.
func bindFlags(cmd *cobra.Command, o *handler.Options, scoped bool) {
	f := cmd.Flags()
	if scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	f.BoolVarP(&o.Follow, "follow", "f", false, "read the metrics again periodically, until interrupted")
	f.DurationVar(&o.Interval, "interval", handler.DefaultInterval, "with --follow, how often to read the metrics")
}

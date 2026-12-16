// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package run is `dhcli run`: one subcommand per entity that can be run, each in its own file,
// which registers itself here.
package run

import (
	"dhcli/entities/function"
	"dhcli/environment"
	"dhcli/output"
	"dhcli/pkg"
	"dhcli/pkg/cmd/wait"
	"dhcli/storekey"

	handler "dhcli/handlers/run"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli run`: `dhcli run <task>` runs a function, the shortcut for
// `dhcli run function`, and every registered subcommand.
func Command() *cobra.Command {
	var o handler.Options
	var id string
	cmd := &cobra.Command{
		Use:   "run <task>",
		Short: "Run a function, or with a subcommand a function, a workflow or a trigger",
		Long: `Run a task of a function: dhcli run <task> is dhcli run function -t <task>. The task is its
kind (python+job) or only its action (job). Core finds the task of the function, or creates it.

With a subcommand, run a function or a workflow, or start a trigger.`,
		Example: "  dhcli run python+job -p my-project -n my-function -f run.yaml\n  dhcli run workflow -p my-project -n my-pipeline -t pipeline",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			if err := wait.Prepare(cmd, &o); err != nil {
				return err
			}
			if storekey.Is(id) {
				k, err := pkg.UseKey(cmd, id, function.Entity)
				if err != nil {
					return err
				}
				if id = k.ID; id == "" {
					o.Name = k.Name
				}
			}
			o.Task = args[0]
			return function.Run(cmd.Context(), env, cmd.OutOrStdout(), id, o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&o.Name, "fn-name", "n", "", "name of the function: its latest version")
	f.StringVarP(&id, "fn-id", "i", "", "id of the function, instead of its name")
	f.StringVarP(&o.File, "file", "f", "", "YAML or JSON run definition: its name, metadata and spec are used")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	cmd.MarkFlagsMutuallyExclusive("fn-name", "fn-id")
	wait.Bind(cmd, &o)
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every run command takes; executable adds -t, -f, --wait and --timeout,
// for functions and workflows.
func bindFlags(cmd *cobra.Command, o *handler.Options, executable bool) {
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&o.Name, "name", "n", "", "run the latest version with this name, instead of an id")
	if executable {
		f.StringVarP(&o.Task, "task", "t", "", "task to run: its kind (python+job) or only its action (job)")
		_ = cmd.MarkFlagRequired("task")
		f.StringVarP(&o.File, "file", "f", "", "YAML or JSON run definition: its name, metadata and spec are used")
		wait.Bind(cmd, o)
	}
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

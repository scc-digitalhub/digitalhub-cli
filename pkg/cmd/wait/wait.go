// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package wait is `dhcli wait`: wait for what Core does in the background, with one subcommand per
// entity.
package wait

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/handlers/utils"
	"dhcli/keys"
	"dhcli/output"

	handler "dhcli/handlers/run"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Command builds `dhcli wait`.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wait <entity>",
		Short: "Wait until a run is done",
	}
	cmd.AddCommand(runCmd())
	return cmd
}

func runCmd() *cobra.Command {
	var o run.WaitOptions
	cmd := &cobra.Command{
		Use:     "run <id>",
		Aliases: []string{"runs"},
		Short:   "Wait until a run is done and print what came out of it",
		Long: `Wait until a run ends or, when it serves, until its service is up, and print its state, the
service, the outputs and the steps of a pipeline; the changes of state are printed on stderr.
It fails when the run does not succeed, printing the end of its log, and when --timeout
expires. Neither the timeout nor Ctrl-C stops the run.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			o.Progress, o.Renew = Progress(cmd.ErrOrStderr()), renewal()
			return run.Wait(cmd.Context(), env, cmd.OutOrStdout(), args[0], o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	BindTimeout(f, &o.Timeout)
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	return cmd
}

// renewal returns how to renew the credentials, adopting the ones another dhcli process stored; nil
// for a token given in an environment variable: the stored ones may be another user's.
func renewal() func() (*environment.Env, error) {
	if os.Getenv(strings.ToUpper(keys.DhCoreAccessToken)) != "" {
		return nil
	}
	return func() (*environment.Env, error) {
		if err := utils.RefreshTokens(); err != nil {
			return nil, err
		}
		return environment.Load()
	}
}

// BindTimeout adds --timeout, which `dhcli run` takes with --wait too.
func BindTimeout(f *pflag.FlagSet, d *time.Duration) {
	f.DurationVar(d, "timeout", 0, "how long to wait before giving up; the run goes on (default: until interrupted)")
}

// Progress returns a callback printing the changes of state of a run on w (stderr).
func Progress(w io.Writer) func(models.State, string) {
	return func(state models.State, message string) {
		line := time.Now().Format(time.TimeOnly) + " " + string(state)
		if message != "" {
			line += ": " + message
		}
		fmt.Fprintln(w, line)
	}
}

// Bind adds --wait and --timeout to a command that creates a run.
func Bind(cmd *cobra.Command, o *handler.Options) {
	cmd.Flags().BoolVar(&o.Wait, "wait", false, "wait until the run is done, as dhcli wait run does")
	BindTimeout(cmd.Flags(), &o.Waiting.Timeout)
}

// Prepare checks the flags of Bind and sets the progress callback.
func Prepare(cmd *cobra.Command, o *handler.Options) error {
	if !o.Wait && cmd.Flags().Changed("timeout") {
		return fmt.Errorf("--timeout applies only with --wait")
	}
	o.Waiting.Progress, o.Renew = Progress(cmd.ErrOrStderr()), renewal()
	return nil
}

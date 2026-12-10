// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package proxy is `dhcli proxy`: open the browser on the service a run exposes.
package proxy

import (
	"dhcli/entities/run"
	"dhcli/environment"

	handler "dhcli/handlers/proxy"

	"github.com/spf13/cobra"
)

// Command builds `dhcli proxy`.
func Command() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:   "proxy [run-id]",
		Short: "Open the browser on the service a run exposes, authenticated",
		Long: `Open the browser on the service a run exposes, authenticated with the proxy of the
environment. Select the run by id, by name (-n), or as the latest RUNNING serve run of a
function (-f, --function).

dhcli serves once, on loopback, a page that posts your credentials to the proxy and moves on
to the service; the browser then talks to the service directly, through the proxy. Unlike
port-forward, no traffic goes through dhcli, so WebSockets, SSE and cookies work as usual.`,
		Example: "  dhcli proxy <run-id> -p my-project\n  dhcli proxy -p my-project -f my-app",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Proxy(cmd.Context(), env, cmd.ErrOrStderr(), RunID(args), o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	BindSelectors(cmd, &o.Name, &o.Function)
	return cmd
}

// BindSelectors adds the flags selecting a serving run other than by id: -n and -f/--function.
func BindSelectors(cmd *cobra.Command, name, function *string) {
	f := cmd.Flags()
	f.StringVarP(name, "name", "n", "", "the latest RUNNING serve run with this name, instead of an id")
	f.StringVarP(function, "function", "f", "", "the latest RUNNING serve run of this function, instead of an id")
	cmd.MarkFlagsMutuallyExclusive("name", "function")
}

// RunID returns the run id argument, or "".
func RunID(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

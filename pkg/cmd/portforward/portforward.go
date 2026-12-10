// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package portforward is `dhcli port-forward`: forward a local port to the service a run exposes.
package portforward

import (
	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/pkg/cmd/proxy"

	handler "dhcli/handlers/portforward"

	"github.com/spf13/cobra"
)

// Command builds `dhcli port-forward`.
func Command() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:   "port-forward [run-id]",
		Short: "Forward a local port to the service a run exposes",
		Long: `Forward a local port to the service a run exposes: every request goes to the service
through the proxy of the environment, with your credentials, renewed as they expire. The
local root is the service root. Select the run by id, by name (-n), or as the latest RUNNING
serve run of a function (-f, --function).`,
		Example: "  dhcli port-forward <run-id> -p my-project -l 8080\n  dhcli port-forward -p my-project -f my-app",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.PortForward(cmd.Context(), env, cmd.ErrOrStderr(), proxy.RunID(args), o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	proxy.BindSelectors(cmd, &o.Name, &o.Function)
	f.IntVarP(&o.Port, "local-port", "l", 0, "local port (default: a free one)")
	f.StringVar(&o.Address, "address", "127.0.0.1", "local address: an IP address or localhost; any non-loopback address lets other hosts use the service with your credentials")
	return cmd
}

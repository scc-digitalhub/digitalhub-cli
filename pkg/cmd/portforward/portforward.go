// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package portforward is `dhcli port-forward`: forward a local port to the service a run exposes.
package portforward

import (
	"errors"
	"fmt"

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
serve run of a function (-f, --function).

With --tcp, forward raw TCP to that port of the service instead (SSH, databases): each local
connection opens its own tunnel through the proxy, and lasts until the credentials it was
opened with expire. It listens on the loopback addresses only, unless --allow-remote-bind.
With --stdio, the one connection is stdin and stdout, as SSH's ProxyCommand wants, e.g.
ProxyCommand dhcli port-forward <run-id> -p my-project --tcp %p --stdio; logs go to stderr.
It needs a proxy that serves TCP tunnels (digitalhub-proxy 1.0 or later).`,
		Example: "  dhcli port-forward <run-id> -p my-project -l 8080\n  dhcli port-forward -p my-project -f my-app\n  dhcli port-forward <run-id> -p my-project --tcp 5432 -l 15432",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if o.AllowRemoteBind && o.TCP == 0 {
				return errors.New("--allow-remote-bind applies to --tcp only")
			}
			if o.Stdio {
				if o.TCP == 0 {
					return errors.New("--stdio applies to --tcp only")
				}
				for _, name := range []string{"local-port", "address", "allow-remote-bind"} {
					if cmd.Flags().Changed(name) {
						return fmt.Errorf("--stdio listens on nothing: --%s does not apply", name)
					}
				}
			}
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
	f.IntVar(&o.TCP, "tcp", 0, "forward raw TCP to this port of the service, over tunnels, instead of HTTP")
	f.BoolVar(&o.Stdio, "stdio", false, "with --tcp, carry stdin and stdout over one tunnel instead of listening, for SSH's ProxyCommand")
	f.BoolVar(&o.AllowRemoteBind, "allow-remote-bind", false, "with --tcp, allow an --address other than loopback: other hosts then use the service with your credentials")
	return cmd
}

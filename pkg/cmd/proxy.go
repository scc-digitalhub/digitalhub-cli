// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"dhcli/handlers/adapter"
	"dhcli/handlers/proxy"
	"dhcli/handlers/utils"
	"dhcli/pkg"
	"dhcli/pkg/flags"

	"github.com/spf13/cobra"
)

var proxyCmd = func() *cobra.Command {
	projectFlag := flags.NewStringFlag("project", "p", "Mandatory", "")
	functionFlag := flags.NewStringFlag("function", "f", "Function name; if provided, the most recent RUNNING run for that function is used instead of a run ID", "")
	nameFlag := flags.NewStringFlag("name", "n", "Run name; if provided, the most recent RUNNING run with that name is used instead of a run ID", "")

	cmd := &cobra.Command{
		Use:   "proxy [run-id]",
		Short: "Open browser with authenticated access to a remote service",
		Long: `Bootstraps an authenticated browser session to the service exposed by the given run.

The CLI starts a temporary localhost HTTP server, opens the browser, and serves
a single page that automatically posts credentials to the remote proxy's /auth
endpoint. The browser then communicates directly with the remote service.

Unlike port-forward, no HTTP traffic is proxied through the CLI. This command
is intended for browser access (WebSockets, SSE, cookies all work naturally).`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project := utils.ResolveProject(*projectFlag.Value)
			if project == "" {
				return errors.New("project flag is mandatory (use --project flag or set PROJECT_NAME env variable)")
			}

			if err := utils.RegisterIniCfgWithViper(pkg.Environment); err != nil {
				return fmt.Errorf("failed to load configuration: %w", err)
			}

			var runID string
			if *functionFlag.Value != "" {
				id, err := adapter.ResolveRunIDByFunctionName(project, *functionFlag.Value, "RUNNING", "serve")
				if err != nil {
					return fmt.Errorf("failed to resolve run ID for function %q: %w", *functionFlag.Value, err)
				}
				runID = id
			} else if *nameFlag.Value != "" {
				id, err := adapter.ResolveRunIDByName(project, *nameFlag.Value, "RUNNING", "serve")
				if err != nil {
					return fmt.Errorf("failed to resolve run ID for name %q: %w", *nameFlag.Value, err)
				}
				runID = id
			} else if len(args) == 1 {
				runID = args[0]
			} else {
				return errors.New("either a run ID argument, --function or --name flag must be provided")
			}

			ctx, cancel := context.WithCancel(cmd.Context())
			defer cancel()

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

			go func() {
				sig := <-sigCh
				utils.GetGlobalLogger().Info("Received signal: " + sig.String())
				cancel()
			}()

			if err := proxy.StartBrowserProxy(ctx, project, runID); err != nil {
				return fmt.Errorf("proxy error: %w", err)
			}
			return nil
		},
	}

	flags.AddFlag(cmd, &projectFlag)
	flags.AddFlag(cmd, &functionFlag)
	flags.AddFlag(cmd, &nameFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(proxyCmd)
}

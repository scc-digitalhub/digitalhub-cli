// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"dhcli/handlers/adapter"
	"dhcli/handlers/proxy"
	"dhcli/handlers/utils"
	"dhcli/pkg"
	"dhcli/pkg/flags"

	"github.com/spf13/cobra"
)

var portForwardCmd = func() *cobra.Command {
	projectFlag := flags.NewStringFlag("project", "p", "Mandatory", "")
	localPortFlag := flags.NewStringFlag("local-port", "l", "Local port for listening (default: random)", "")
	functionFlag := flags.NewStringFlag("function", "f", "Function name; if provided, the most recent RUNNING run for that function is used instead of a run ID", "")
	nameFlag := flags.NewStringFlag("name", "n", "Run name; if provided, the most recent RUNNING run with that name is used instead of a run ID", "")

	cmd := &cobra.Command{
		Use:   "port-forward [run-id]",
		Short: "Start local port-forward for a specific run",
		Long:  "Starts a local port-forward that tunnels requests to the service URL resolved from the run resource, through the configured remote proxy with Authorization",
		Args:  cobra.MaximumNArgs(1),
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

			// Parse local port
			localPort := 0
			if *localPortFlag.Value != "" {
				port, err := strconv.Atoi(*localPortFlag.Value)
				if err != nil || port < 0 || port > 65535 {
					return fmt.Errorf("invalid local port: %s", *localPortFlag.Value)
				}
				localPort = port
			}

			// Create a context that can be cancelled by signals
			ctx, cancel := context.WithCancel(cmd.Context())
			defer cancel()

			// Handle shutdown signals
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

			go func() {
				sig := <-sigCh
				utils.GetGlobalLogger().Info("Received signal: " + sig.String())
				cancel()
			}()

			// Start the port-forward
			if err := proxy.StartPortForward(ctx, project, runID, localPort); err != nil {
				// Graceful shutdown returns http.ErrServerClosed - this is expected
				if !errors.Is(err, http.ErrServerClosed) {
					return fmt.Errorf("port-forward error: %w", err)
				}
			}
			return nil
		},
	}

	flags.AddFlag(cmd, &projectFlag)
	flags.AddFlag(cmd, &localPortFlag)
	flags.AddFlag(cmd, &functionFlag)
	flags.AddFlag(cmd, &nameFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(portForwardCmd)
}

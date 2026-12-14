// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"dhcli/handlers/utils"
	"dhcli/keys"
	"dhcli/mcpserver"
	"dhcli/pkg"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	var allowWrite bool
	var dirs []string
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve the platform to agents over the Model Context Protocol",
		Long: `Start a Model Context Protocol (MCP) server over stdio, for agents such as Claude Code.

The tools do what the commands do: get, list, create, update and delete
entities, run functions and workflows and wait for them, start and stop triggers,
stop and resume runs, read run logs and metrics, upload and download files.

The server is bound to one environment for its whole life: the one given with
--env, or the current environment. It only reads (entities, run logs and
metrics), unless it is started with --allow-write. No tool returns the value of
a secret, but with --allow-write an agent can run code that prints one. A login in a terminal
(dhcli login) takes effect without restarting it.

Local files (code of functions, uploads, downloads) are read and written only in
the folders given with --dir; by default in the folder the server starts in,
unless that is the root, the home folder or one above it.

dhcli init --agent --mcp registers it in a project. To register it by hand with
Claude Code:
  claude mcp add dhcli -- dhcli mcp -e <environment>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runMCP(cmd.Context(), allowWrite, dirs)
		},
	}
	cmd.Flags().BoolVar(&allowWrite, "allow-write", false, "also offer the tools that change things: create, update and delete entities, run, stop and resume, upload and download files")
	cmd.Flags().StringArrayVar(&dirs, "dir", nil, "folder the tools may read and write files in; repeat it for more (default: the current folder)")
	pkg.RegisterCommand(cmd)
}

// runMCP serves MCP over stdin/stdout until the client disconnects or the process receives
// SIGINT or SIGTERM.
func runMCP(ctx context.Context, allowWrite bool, dirs []string) error {
	endpoint := viper.GetString(keys.DhCoreEndpoint)
	if endpoint == "" {
		return errors.New("no environment configured: register one with 'dhcli register <endpoint>' or select one with --env")
	}
	env := viper.GetString(keys.CurrentEnvironment)
	dirs, err := mcpserver.Directories(defaultDirs(dirs))
	if err != nil {
		return fmt.Errorf("--dir: %w", err)
	}

	// Stdout carries the protocol. Anything else printed by the process from here on, for the
	// rest of its life, goes to stderr instead of corrupting it.
	stdin, stdout := os.Stdin, os.Stdout
	os.Stdout = os.Stderr

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	opts := mcpserver.Options{
		AllowWrite:  allowWrite,
		Dirs:        dirs,
		Version:     pkg.Version(),
		Environment: env,
		Endpoint:    endpoint,
	}
	log.Printf("dhcli mcp: serving environment %q (%s) from %s, %s, files in %v", env, endpoint, utils.GetIniPath(), opts.Mode(), dirs)

	server := mcpserver.NewServer(mcpserver.EnvironmentLoader(), opts)
	err = server.Run(ctx, &mcp.IOTransport{Reader: stdin, Writer: stdout})
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("mcp server stopped: %w", err)
	}
	return nil
}

// defaultDirs returns dirs, or the current folder when there are none: an agent starts the server
// in the project it works on. Desktop clients start it in the root or the home folder, which, like
// the ones above home, are too much to open without being asked.
func defaultDirs(dirs []string) []string {
	if len(dirs) > 0 {
		return dirs
	}
	wd, err := os.Getwd()
	if err != nil || wd == filepath.Dir(wd) {
		return nil
	}
	if home, err := os.UserHomeDir(); err == nil {
		// the home folder, or one above it
		if rel, err := filepath.Rel(wd, home); err == nil && filepath.IsLocal(rel) {
			return nil
		}
	}
	return []string{wd}
}

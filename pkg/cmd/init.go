// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	initialize "dhcli/handlers/init"
	"dhcli/keys"
	"dhcli/pkg"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	var o initialize.Options
	var environment string
	cmd := &cobra.Command{
		Use:   "init [path]",
		Short: "Initialize a virtual environment, .env, agent templates, local configuration and MCP configuration",
		Long:  "By default, initializes a Python virtual environment, writes a .env file, installs agent templates, writes a local .dhcore.ini file and adds the Core MCP server to .mcp.json, in that order; the MCP step is skipped when the Core publishes no MCP endpoint. Use any combination of --venv, --env-file, --agent, --config and --mcp to run only the selected steps. Finally, .gitignore is created or updated for the outputs of the selected steps; use --skip-gitignore to opt out. Paths outside the current directory cannot be ignored by this file. Git ignore rules do not untrack files already tracked by Git. The optional path applies to the venv and defaults to .venv. An existing valid venv is reused after confirmation, or updated without prompting with --overwrite. --overwrite upgrades DigitalHub packages in place without recreating the venv; dependencies may also change. A new venv uses python3 when the Core supports its version; otherwise uv gets the highest version the Core supports, downloading it if needed, or the highest supported python3.X on PATH is used. --python X.Y requests a version, which must be one the Core supports when it lists them. When the Core does not list its Python versions, python3 is used, and it must be 3.9 or later. When the venv cannot be created without uv (no supported Python, or no venv module) and uv is not on PATH, init offers in a terminal to download a pinned uv for its own use into $XDG_DATA_HOME/dhcli (by default ~/.local/share/dhcli, or ~/Library/Application Support/dhcli on macOS), where uv also keeps the Pythons it downloads; nothing else is changed, and later runs reuse it. An existing venv is not recreated: with --python it must use that version, and a version the Core does not support only gets a warning. --pre includes pre-release dependencies when initializing a venv. The .env, .dhcore.ini and agent templates are written in the current working directory. The local .dhcore.ini contains only the selected environment and is replaced entirely with --overwrite. DH_CONFIG takes precedence over the local file. Agent templates are fetched from the CLI repository (falling back to embedded templates if offline), with knowledge links pinned to the docs branch of the connected Core version: its patch branch, or the closest lower patch branch with a knowledge base, else its major.minor branch. Existing differing files are not overwritten unless --overwrite is passed; embedded agent templates never overwrite existing files. An existing .env is merged when overwritten, preserving custom variables unless replaced by exported values; formatting and comments are normalized. The MCP server in .mcp.json is named after the Core, with the current access token as its Authorization header, which expires, and a headersHelper running `dhcli credentials -p mcp -o json`, which prints a renewed one, for clients that support it (Claude Code), and the Core's public client as oauthClientId, for clients that sign in to the Core themselves when it expires (VS Code Copilot); other servers in the file are kept, and an existing server of that name is replaced only with --overwrite. The configuration files and .mcp.json are written with owner-only permissions and may contain credentials. Use --env NAME or -e NAME to select a registered environment.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				o.VenvPath = args[0]
			}
			o.Environment = viper.GetString(keys.CurrentEnvironment)
			return initialize.Run(cmd.ErrOrStderr(), o)
		},
	}
	f := cmd.Flags()
	f.StringVar(&environment, "environment", "", "registered environment to use (overrides --env)")
	f.BoolVar(&o.Venv, "venv", false, "initialize a Python virtual environment")
	f.BoolVar(&o.EnvFile, "env-file", false, "write configuration and credentials to a local .env file")
	f.StringVar(&o.Python, "python", "", "Python version (major.minor) for a new virtual environment")
	f.BoolVar(&o.Pre, "pre", false, "include pre-release versions when installing")
	f.BoolVar(&o.Agent, "agent", false, "install the latest agent templates (or the embedded ones), with knowledge links for the connected Core version")
	f.BoolVar(&o.Config, "config", false, "write the current environment to a local .dhcore.ini file")
	f.BoolVar(&o.MCP, "mcp", false, "add the Core MCP server to a local .mcp.json file, for agents and IDEs")
	f.BoolVar(&o.Overwrite, "overwrite", false, "update an existing venv and initialization files without asking")
	f.BoolVar(&o.SkipGitignore, "skip-gitignore", false, "do not create or update .gitignore")
	pkg.RegisterCommand(cmd)
}

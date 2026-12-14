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
		Short: "Initialize a virtual environment, .env, agent templates and local configuration",
		Long:  "By default, initializes a Python virtual environment, writes a .env file, installs agent templates and writes a local .dhcore.ini file, in that order. Use any combination of --venv, --env-file, --agent and --config to run only the selected steps. Finally, .gitignore is created or updated for the outputs of the selected steps; use --skip-gitignore to opt out. Paths outside the current directory cannot be ignored by this file. Git ignore rules do not untrack files already tracked by Git. The optional path applies to the venv and defaults to .venv. An existing valid venv is reused after confirmation, or updated without prompting with --overwrite. --overwrite upgrades DigitalHub packages in place without recreating the venv; dependencies may also change. --pre includes pre-release dependencies when initializing a venv. The .env, .dhcore.ini and agent templates are written in the current working directory. The local .dhcore.ini contains only the selected environment and is replaced entirely with --overwrite. DH_CONFIG takes precedence over the local file. Agent templates are fetched from the CLI repository (falling back to embedded templates if offline), with knowledge links pinned to the connected Core's major.minor docs branch. --mcp installs their MCP edition instead, the one built into this dhcli, for agents that use the tools of the dhcli MCP server (dhcli mcp), with the skills in .agents/skills and .claude/skills, and registers the server, read-only, in .mcp.json. Existing differing files are not overwritten unless --overwrite is passed; embedded agent templates never overwrite existing files. An existing .env is merged when overwritten, preserving custom variables unless replaced by exported values; formatting and comments are normalized. Both configuration files are written with owner-only permissions and may contain credentials. Use --env NAME or -e NAME to select a registered environment.",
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
	f.BoolVar(&o.Pre, "pre", false, "include pre-release versions when installing")
	f.BoolVar(&o.Agent, "agent", false, "install the latest agent templates (or the embedded ones), with knowledge links for the connected Core version")
	f.BoolVar(&o.MCP, "mcp", false, "with the agent step, install the agent templates for the tools of the dhcli MCP server, and register the server in .mcp.json")
	f.BoolVar(&o.Config, "config", false, "write the current environment to a local .dhcore.ini file")
	f.BoolVar(&o.Overwrite, "overwrite", false, "update an existing venv and initialization files without asking")
	f.BoolVar(&o.SkipGitignore, "skip-gitignore", false, "do not create or update .gitignore")
	pkg.RegisterCommand(cmd)
}

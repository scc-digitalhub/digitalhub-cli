// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"errors"
	"fmt"
	"io"

	"dhcli/keys"
	"dhcli/templates"
)

// Options select and tune the steps of `dhcli init`.
type Options struct {
	// Environment is the registered environment the workspace is for.
	Environment string
	// Venv, EnvFile, Agent and Config select the steps; none selected means all.
	Venv, EnvFile, Agent, Config bool
	// VenvPath is where the virtual environment goes; .venv by default.
	VenvPath string
	// Pre includes pre-release packages in the virtual environment.
	Pre bool
	// Overwrite updates what exists without asking.
	Overwrite bool
	// SkipGitignore leaves .gitignore alone.
	SkipGitignore bool
	// MCP installs the MCP edition of the agent templates, which uses the tools of the dhcli MCP
	// server, and registers the server in .mcp.json. Requires the agent step.
	MCP bool
}

// Run performs the selected steps, in order: virtual environment, .env, agent templates, local
// configuration; then it ignores their outputs in .gitignore. Notices go to w.
func Run(w io.Writer, o Options) error {
	if !o.Venv && !o.EnvFile && !o.Agent && !o.Config {
		o.Venv, o.EnvFile, o.Agent, o.Config = true, true, true, true
	}
	if !o.Venv && o.VenvPath != "" {
		return errors.New("a path requires the venv step")
	}
	if !o.Venv && o.Pre {
		return errors.New("--pre requires the venv step")
	}
	if o.MCP && !o.Agent {
		return errors.New("--mcp requires the agent step")
	}

	var paths []string
	if o.Venv {
		path := o.VenvPath
		if path == "" {
			path = ".venv"
		}
		if err := initVenv(path, o.Environment, o.Pre, o.Overwrite); err != nil {
			return fmt.Errorf("venv: %w", err)
		}
		paths = append(paths, path)
	}
	if o.EnvFile {
		if err := exportEnvFile(".env", o.Overwrite); err != nil {
			return fmt.Errorf(".env: %w", err)
		}
		fmt.Fprintln(w, "Configuration and credentials written to .env (owner-only permissions). Keep this file out of version control.")
		paths = append(paths, ".env")
	}
	if o.Agent {
		if err := installAgentWorkspace(o.Overwrite, o.MCP); err != nil {
			return fmt.Errorf("agent templates: %w", err)
		}
		paths = append(paths, "AGENTS.md", "CLAUDE.md", templates.SkillsDir)
		if o.MCP {
			if err := registerMCPServer(w, o.Environment, o.Overwrite); err != nil {
				return fmt.Errorf("%s: %w", mcpConfigName, err)
			}
			// not .mcp.json: it is made to be shared, and holds no credentials
			paths = append(paths, templates.ClaudeSkillsDir)
		}
	}
	if o.Config {
		if err := writeLocalConfig(keys.IniName, o.Overwrite); err != nil {
			return fmt.Errorf("%s: %w", keys.IniName, err)
		}
		fmt.Fprintf(w, "Current environment written to %s (owner-only permissions). Keep this file out of version control.\n", keys.IniName)
		paths = append(paths, keys.IniName)
	}
	if o.SkipGitignore {
		return nil
	}
	return updateGitignore(paths)
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"dhcli/keys"
)

// Options select and tune the steps of `dhcli init`.
type Options struct {
	// Environment is the registered environment the workspace is for.
	Environment string
	// Venv, EnvFile, Agent, Config and MCP select the steps; none selected means all.
	Venv, EnvFile, Agent, Config, MCP bool
	// VenvPath is where the virtual environment goes; .venv by default.
	VenvPath string
	// Python is the Python version (major.minor) for a new virtual environment; by default one the
	// Core supports, or python3.
	Python string
	// Pre includes pre-release packages in the virtual environment.
	Pre bool
	// Overwrite updates what exists without asking.
	Overwrite bool
	// SkipGitignore leaves .gitignore alone.
	SkipGitignore bool
}

// Run performs the selected steps, in order: virtual environment, .env, agent templates, local
// configuration, MCP client configuration; then it ignores their outputs in .gitignore. Notices go to w.
func Run(w io.Writer, o Options) error {
	// Without selected steps, the MCP step is skipped when the Core has no MCP server.
	all := !o.Venv && !o.EnvFile && !o.Agent && !o.Config && !o.MCP
	if all {
		o.Venv, o.EnvFile, o.Agent, o.Config, o.MCP = true, true, true, true, true
	}
	if !o.Venv && o.VenvPath != "" {
		return errors.New("a path requires the venv step")
	}
	if !o.Venv && o.Pre {
		return errors.New("--pre requires the venv step")
	}
	if o.Python != "" {
		if !o.Venv {
			return errors.New("--python requires the venv step")
		}
		if _, _, ok := parsePythonVersion(o.Python); !ok || strings.Count(o.Python, ".") != 1 {
			return fmt.Errorf("--python takes a major.minor version, such as 3.12: %q", o.Python)
		}
	}

	var paths []string
	if o.Venv {
		path := o.VenvPath
		if path == "" {
			path = ".venv"
		}
		if err := initVenv(path, o.Environment, o.Python, o.Pre, o.Overwrite); err != nil {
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
		if err := installAgentWorkspace(o.Overwrite); err != nil {
			return fmt.Errorf("agent templates: %w", err)
		}
		paths = append(paths, "AGENTS.md", "CLAUDE.md", ".agents/skills")
	}
	if o.Config {
		if err := writeLocalConfig(keys.IniName, o.Overwrite); err != nil {
			return fmt.Errorf("%s: %w", keys.IniName, err)
		}
		fmt.Fprintf(w, "Current environment written to %s (owner-only permissions). Keep this file out of version control.\n", keys.IniName)
		paths = append(paths, keys.IniName)
	}
	if o.MCP {
		written, err := writeMCPConfig(mcpConfigName, o.Environment, o.Overwrite, !all)
		if err != nil {
			return fmt.Errorf("%s: %w", mcpConfigName, err)
		}
		if written {
			fmt.Fprintf(w, "MCP server written to %s (owner-only permissions), with the current access token. Keep this file out of version control.\n", mcpConfigName)
			paths = append(paths, mcpConfigName)
		}
	}
	if o.SkipGitignore {
		return nil
	}
	return updateGitignore(paths)
}

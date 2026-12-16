// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package mcpserver serves the platform to agents as Model Context Protocol tools. The tools
// validate their arguments and shape the results; the work is done by the same entity functions
// the commands call, so agents get the rules of the CLI unchanged.
package mcpserver

import (
	"fmt"
	"strings"
	"time"

	"dhcli/environment"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Default deadlines of the tool calls.
const (
	// CallTimeout bounds a call to Core.
	CallTimeout = 2 * time.Minute
	// TransferTimeout bounds an upload or a download, which move whole files.
	TransferTimeout = 15 * time.Minute
	// DeleteWait is how long delete_entity waits for Core to complete a deletion: many clients
	// give up on a call after a minute.
	DeleteWait = 45 * time.Second
)

// Loader returns the environment a call works with. It is called before every call, so that a
// long-running server always uses the newest credentials.
type Loader func() (*environment.Env, error)

// Options configures the server.
type Options struct {
	// AllowWrite also offers the tools that change things.
	AllowWrite bool
	// Dirs are the only folders the tools read and write files in, as Directories returns them.
	Dirs []string
	// Version is the dhcli version reported to clients.
	Version string
	// Environment and Endpoint name the environment the server is bound to.
	Environment string
	Endpoint    string
	// Timeouts; zero means the defaults above.
	CallTimeout     time.Duration
	TransferTimeout time.Duration
	DeleteWait      time.Duration
}

// Mode names what the server allows, for the instructions and the startup log.
func (o Options) Mode() string {
	if o.AllowWrite {
		return "read-write"
	}
	return "read-only"
}

// NewServer returns an MCP server whose tools work with the environments load returns.
func NewServer(load Loader, opts Options) *mcp.Server {
	s := mcp.NewServer(
		&mcp.Implementation{Name: "dhcli", Version: opts.Version},
		&mcp.ServerOptions{Instructions: instructions(opts)},
	)
	t := &tools{
		load:            load,
		dirs:            opts.Dirs,
		callTimeout:     orDefault(opts.CallTimeout, CallTimeout),
		transferTimeout: orDefault(opts.TransferTimeout, TransferTimeout),
		deleteWait:      orDefault(opts.DeleteWait, DeleteWait),
	}
	t.register(s, opts.AllowWrite)
	return s
}

func orDefault(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

func instructions(opts Options) string {
	text := fmt.Sprintf("Tools for the DigitalHub platform environment %q at %s. Mode: %s. "+
		"An entity is addressed by its key (store://...), which the results about it start with, or by its type, project and id or name. "+
		"A key without an id, or a name, is the latest version.",
		opts.Environment, opts.Endpoint, opts.Mode())
	if opts.AllowWrite {
		text += " After run_function or run_workflow call wait_run until done is true."
		if len(opts.Dirs) > 0 {
			text += " Local files are read and written only in: " + strings.Join(opts.Dirs, ", ") + "."
		}
	}
	return text
}

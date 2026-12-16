// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"dhcli/environment"
	"dhcli/input"
	"dhcli/output"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// jsonOutput is the output format the tools ask the entity functions for.
const jsonOutput = string(output.JSON)

// tools holds the tool handlers and what they need.
type tools struct {
	load            Loader
	dirs            directories
	callTimeout     time.Duration
	transferTimeout time.Duration
	deleteWait      time.Duration
}

// begin loads the environment for a call and applies its deadline. The caller must call done.
func (t *tools) begin(ctx context.Context, timeout time.Duration) (context.Context, *environment.Env, context.CancelFunc, error) {
	ctx, done := context.WithTimeout(ctx, timeout)
	type loaded struct {
		env *environment.Env
		err error
	}
	ready := make(chan loaded, 1)
	go func() { // it may renew the configuration and the credentials, and wait for another call
		env, err := t.load()
		ready <- loaded{env, err}
	}()
	select {
	case l := <-ready:
		if l.err != nil {
			done()
			return nil, nil, nil, l.err
		}
		return ctx, l.env, done, nil
	case <-ctx.Done():
		done()
		return nil, nil, nil, fmt.Errorf("the platform did not answer while checking the credentials: %w", ctx.Err())
	}
}

// addTool adds a tool. Its result is declared as any: the SDK sorts the fields of a result with a
// declared type by name, and results start with the key.
func addTool[In, Out any](s *mcp.Server, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	mcp.AddTool(s, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		// the SDK has checked and decoded the arguments; again, to keep numbers as they are written
		if len(req.Params.Arguments) > 0 {
			var exact In
			if err := input.Decode(req.Params.Arguments, &exact); err != nil {
				return nil, nil, err
			}
			in = exact
		}
		res, out, err := handler(ctx, req, in)
		return res, out, err
	})
}

// callJSON runs an entity function that prints JSON and decodes what it printed.
func callJSON[T any](fn func(w io.Writer) error) (T, error) {
	var out T
	var buf bytes.Buffer
	if err := fn(&buf); err != nil {
		return out, err
	}
	if err := input.Decode(buf.Bytes(), &out); err != nil {
		return out, fmt.Errorf("unexpected output: %w", err)
	}
	return out, nil
}

// flagArgs are the command flags that error messages of the entity functions name, and the tool
// arguments that mean the same.
var flagArgs = strings.NewReplacer(
	"use --overwrite", "set overwrite",
	"use --add", "set add",
	"remove --wait=false", "leave out no_wait",
	"use -t, e.g. -t job", "set task, e.g. job",
	"the file is for id", "the definition is for id",
	"use --kind or a file with -f", "set it in the definition",
)

// flag matches any other flag of a command: the tool argument that means the same is called the
// same. --dir is the server's own, and has no argument.
var flag = regexp.MustCompile(`(^|[\s(])--[a-z][a-z-]*[a-z]`)

// toolError rewords an error of an entity function for an agent: it names tool arguments
// instead of command flags.
func toolError(what string, err error) error {
	msg := flag.ReplaceAllStringFunc(flagArgs.Replace(err.Error()), func(f string) string {
		before, name, _ := strings.Cut(f, "--")
		if name == "dir" {
			return f
		}
		return before + strings.ReplaceAll(name, "-", "_")
	})
	return &reworded{msg: what + ": " + msg, err: err}
}

// reworded is an error with another message, which keeps its cause for errors.Is and As.
type reworded struct {
	msg string
	err error
}

func (r *reworded) Error() string { return r.msg }
func (r *reworded) Unwrap() error { return r.err }

// entity is an entity as the tools return it, its key first.
type entity struct {
	Key        string           `json:"key,omitempty"`
	ID         string           `json:"id,omitempty"`
	Name       string           `json:"name,omitempty"`
	Kind       string           `json:"kind,omitempty"`
	Project    string           `json:"project,omitempty"`
	User       string           `json:"user,omitempty"`
	Entity     string           `json:"entity,omitempty"` // of an extension
	Parent     string           `json:"parent,omitempty"` // of an extension
	Metadata   map[string]any   `json:"metadata,omitempty"`
	Spec       map[string]any   `json:"spec,omitempty"`
	Status     map[string]any   `json:"status,omitempty"`
	Extensions []map[string]any `json:"extensions,omitempty"`
}

// shown returns e as it is when full, otherwise with the part of the status every entity has, its
// state and message: what else is in it depends on the kind, and can reach 100 KB for a run.
func (e entity) shown(full bool) entity {
	if full || e.Status == nil {
		return e
	}
	status := map[string]any{}
	for _, k := range []string{"state", "message"} {
		if v, ok := e.Status[k]; ok {
			status[k] = v
		}
	}
	e.Status = status
	return e
}

// summary is what an agent needs to pick an entity from a list.
type summary struct {
	Key     string `json:"key,omitempty"`
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Kind    string `json:"kind,omitempty"`
	State   any    `json:"state,omitempty"`
	Created any    `json:"created,omitempty"`
	Updated any    `json:"updated,omitempty"`
}

func (e entity) summary() summary {
	return summary{e.Key, e.ID, e.Name, e.Kind, e.Status["state"], e.Metadata["created"], e.Metadata["updated"]}
}

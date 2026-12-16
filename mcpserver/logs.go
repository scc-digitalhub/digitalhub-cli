// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"fmt"
	"io"

	"dhcli/entities/run"
	"dhcli/handlers/get"
	runlog "dhcli/handlers/log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// How many lines get_run_logs returns.
const (
	defaultLogTail = 200
	maxLogTail     = 5000
)

// logsInput is the input of get_run_logs.
type logsInput struct {
	Key       string `json:"key,omitempty" jsonschema:"the key of the run (store://...), instead of project and id"`
	Project   string `json:"project,omitempty" jsonschema:"the project the run belongs to"`
	ID        string `json:"id,omitempty" jsonschema:"the id of the run"`
	Container string `json:"container,omitempty" jsonschema:"the container to show; by default the one running the function's code. The result lists them all"`
	Tail      *int   `json:"tail,omitempty" jsonschema:"how many of the last lines to return: 1 to 5000, default 200"`
}

// logsOutput is the result of get_run_logs.
type logsOutput struct {
	Key        string   `json:"key"`
	State      any      `json:"state,omitempty"`
	Container  string   `json:"container,omitempty"`
	Containers []string `json:"containers"`
	Log        string   `json:"log"`
	Note       string   `json:"note,omitempty"`
}

func (t *tools) registerLogs(s *mcp.Server) {
	addTool(s, &mcp.Tool{
		Name:  "get_run_logs",
		Title: "Get run logs",
		Description: "Get the last lines of a run's log, by default of the container running the function's code; " +
			"containers lists every container of the run. Core keeps only the end of a long log, and adds new lines every few seconds. " +
			"A run that has not started has no logs yet.",
		InputSchema: mustSchema[logsInput](),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.getRunLogs)
}

func (t *tools) getRunLogs(ctx context.Context, _ *mcp.CallToolRequest, in logsInput) (*mcp.CallToolResult, logsOutput, error) {
	x, err := resolve(run.Entity, true, ref{key: in.Key, project: in.Project, id: in.ID})
	if err != nil {
		return nil, logsOutput{}, err
	}
	tail := defaultLogTail
	if in.Tail != nil {
		tail = *in.Tail
	}
	if tail < 1 || tail > maxLogTail {
		return nil, logsOutput{}, fmt.Errorf("tail must be between 1 and %d", maxLogTail)
	}

	ctx, env, done, err := t.begin(ctx, t.callTimeout)
	if err != nil {
		return nil, logsOutput{}, err
	}
	defer done()
	r, err := callJSON[entity](func(w io.Writer) error {
		return run.Get(ctx, env, w, x.id, get.Options{Project: x.project, Output: jsonOutput})
	})
	if err != nil {
		return nil, logsOutput{}, toolError("get run logs", err)
	}
	out := logsOutput{Key: r.Key, State: r.Status["state"], Containers: []string{}}
	list, err := run.Logs(ctx, env, x.project, x.id)
	if err != nil {
		return nil, logsOutput{}, toolError("get run logs", err)
	}
	if len(list) == 0 {
		out.Note = "the run has no logs yet: it may not have started"
		return nil, out, nil
	}
	l, err := runlog.Pick(list, in.Container, run.Entity, x.id)
	if err != nil {
		return nil, logsOutput{}, toolError("get run logs", err)
	}
	out.Container, out.Containers, out.Log = runlog.Name(l), runlog.Names(list), runlog.Tail(string(l.Content), tail)
	return nil, out, nil
}

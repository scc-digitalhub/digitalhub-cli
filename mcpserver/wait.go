// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"fmt"
	"time"

	"dhcli/entities/run"
	"dhcli/environment"
	runner "dhcli/handlers/run"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// How long one call waits for a run, in seconds. Clients give up on a call that takes long, many
// after a minute, so a wait is cut short and called again.
const (
	defaultWaitSeconds = 45
	maxWaitSeconds     = 600
)

// waitInput is the input of wait_run.
type waitInput struct {
	Key     string `json:"key,omitempty" jsonschema:"the key of the run (store://...), instead of project and id"`
	Project string `json:"project,omitempty" jsonschema:"the project the run belongs to"`
	ID      string `json:"id,omitempty" jsonschema:"the id of the run"`
	Timeout *int   `json:"timeout_seconds,omitempty" jsonschema:"how many seconds to wait at most: 1 to 600, default 45. Raise it only if your client allows calls that long"`
}

func (t *tools) registerWait(s *mcp.Server) {
	addTool(s, &mcp.Tool{
		Name:  "wait_run",
		Title: "Wait for a run",
		Description: "Wait until a run is done: ended, or for a service, up. Returns its state, message and duration, its outputs (keys by name), " +
			"the service with its url, the step runs of a pipeline, and the last lines of its log when it ended. " +
			"When done is false the time was up and the run goes on: call again. Use this instead of reading the run repeatedly.",
		InputSchema: mustSchema[waitInput](),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.waitRun)
}

func (t *tools) waitRun(ctx context.Context, req *mcp.CallToolRequest, in waitInput) (*mcp.CallToolResult, run.Outcome, error) {
	x, err := resolve(run.Entity, true, ref{key: in.Key, project: in.Project, id: in.ID})
	if err != nil {
		return nil, run.Outcome{}, err
	}
	timeout, err := waitTime(in.Timeout)
	if err != nil {
		return nil, run.Outcome{}, err
	}
	ctx, env, done, err := t.begin(ctx, t.callTimeout+timeout)
	if err != nil {
		return nil, run.Outcome{}, err
	}
	defer done()
	out, err := t.follow(ctx, env, req, x.project, x.id, timeout)
	return nil, out, err
}

func waitTime(seconds *int) (time.Duration, error) {
	s := defaultWaitSeconds
	if seconds != nil {
		s = *seconds
	}
	if s < 1 || s > maxWaitSeconds {
		return 0, fmt.Errorf("timeout_seconds must be between 1 and %d", maxWaitSeconds)
	}
	return time.Duration(s) * time.Second, nil
}

// follow waits for a run, telling the client every new state when it asked for progress.
func (t *tools) follow(ctx context.Context, env *environment.Env, req *mcp.CallToolRequest, project, id string, timeout time.Duration) (run.Outcome, error) {
	o := run.WaitOptions{Project: project, Waiting: runner.Waiting{Timeout: timeout}, Renew: t.load}
	if token := req.Params.GetProgressToken(); token != nil {
		step := 0.0
		o.Progress = func(state models.State, message string) {
			step++
			text := string(state)
			if message != "" {
				text += ": " + message
			}
			// a client that misses it still gets the result
			_ = req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{ProgressToken: token, Progress: step, Message: text})
		}
	}
	out, err := run.Follow(ctx, env, id, o)
	if err != nil {
		return run.Outcome{}, toolError("wait for run "+id, err)
	}
	return out, nil
}

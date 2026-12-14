// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"dhcli/entities"
	"dhcli/entities/function"
	"dhcli/entities/run"
	"dhcli/entities/trigger"
	"dhcli/entities/workflow"
	"dhcli/environment"
	"dhcli/handlers/resume"
	runner "dhcli/handlers/run"
	"dhcli/handlers/stop"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// runInput is the input of run_function and run_workflow.
type runInput struct {
	Key      string         `json:"key,omitempty" jsonschema:"the key of the %s to run (store://...), instead of project, id and name; without an id in it, its latest version"`
	Project  string         `json:"project,omitempty" jsonschema:"the project of the %s"`
	ID       string         `json:"id,omitempty" jsonschema:"the id of the %s to run"`
	Name     string         `json:"name,omitempty" jsonschema:"the name of the %s, instead of its id, to run its latest version"`
	Task     string         `json:"task" jsonschema:"the task to run: its kind, e.g. python+job or hera+pipeline, or only its action, e.g. job, which is prefixed with the runtime"`
	Spec     map[string]any `json:"spec,omitempty" jsonschema:"fields of the run's spec, e.g. parameters, inputs, resources, envs, secrets; the task and the %s are set by the tool"`
	RunName  string         `json:"run_name,omitempty" jsonschema:"a name for the run; Core picks one otherwise"`
	Metadata map[string]any `json:"metadata,omitempty" jsonschema:"metadata of the run, e.g. description and labels"`
	Wait     bool           `json:"wait,omitempty" jsonschema:"wait for the run and return what came out of it, as wait_run does"`
	Timeout  *int           `json:"timeout_seconds,omitempty" jsonschema:"with wait: how many seconds to wait at most, 1 to 600, default 45. Raise it only if your client allows calls that long"`
}

// runRefInput is the input of stop_run and resume_run.
type runRefInput struct {
	Key     string `json:"key,omitempty" jsonschema:"the key of the run (store://...), instead of project and id"`
	Project string `json:"project,omitempty" jsonschema:"the project the run belongs to"`
	ID      string `json:"id,omitempty" jsonschema:"the id of the run"`
}

// triggerInput is the input of start_trigger and stop_trigger.
type triggerInput struct {
	Key     string `json:"key,omitempty" jsonschema:"the key of the trigger (store://...), instead of project, id and name"`
	Project string `json:"project,omitempty" jsonschema:"the project the trigger belongs to"`
	ID      string `json:"id,omitempty" jsonschema:"the id of the trigger"`
	Name    string `json:"name,omitempty" jsonschema:"the name of the trigger, instead of its id"`
}

// starters are the entity functions that start a run, for every entity that can be run.
var starters = map[string]func(ctx context.Context, env *environment.Env, w io.Writer, id string, o runner.Options) error{
	function.Entity: function.Run,
	workflow.Entity: workflow.Run,
}

// runNotes tell what is particular to running an entity.
var runNotes = map[string]string{
	workflow.Entity: " A workflow is built once (its build task), then each run of its pipeline task executes it.",
}

func (t *tools) registerRuns(s *mcp.Server) {
	for _, name := range entities.Names(func(e entities.Entity) bool { return e.Runnable }) {
		start := starters[name]
		addTool(s, &mcp.Tool{
			Name:  "run_" + name,
			Title: "Run " + name,
			Description: "Run a task of a " + name + " and return the new run, with its key. Core finds the task of that kind, or creates it." + runNotes[name] +
				" Every call starts a new run: then call wait_run, or set wait to wait for it in the same call.",
			InputSchema: runSchema(name),
			Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
		}, func(ctx context.Context, req *mcp.CallToolRequest, in runInput) (*mcp.CallToolResult, any, error) {
			out, err := t.start(ctx, req, name, start, in)
			return nil, out, err
		})
	}

	addTool(s, &mcp.Tool{
		Name:        "stop_run",
		Title:       "Stop run",
		Description: "Stop a run: a job is interrupted, a service stops serving. Returns the run with its new state.",
		InputSchema: mustSchema[runRefInput](),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in runRefInput) (*mcp.CallToolResult, entity, error) {
		return t.act(ctx, "stop run", run.Entity, ref{key: in.Key, project: in.Project, id: in.ID}, func(ctx context.Context, env *environment.Env, w io.Writer, x target) error {
			return run.Stop(ctx, env, w, x.id, stop.Options{Project: x.project, Output: jsonOutput})
		})
	})

	addTool(s, &mcp.Tool{
		Name:  "resume_run",
		Title: "Resume run",
		Description: "Resume a stopped run. Core decides by its kind, and refuses most, jobs and python services included: " +
			"then start a new run instead. Returns the run with its new state.",
		InputSchema: mustSchema[runRefInput](),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in runRefInput) (*mcp.CallToolResult, entity, error) {
		return t.act(ctx, "resume run", run.Entity, ref{key: in.Key, project: in.Project, id: in.ID}, func(ctx context.Context, env *environment.Env, w io.Writer, x target) error {
			return run.Resume(ctx, env, w, x.id, resume.Options{Project: x.project, Output: jsonOutput})
		})
	})

	addTool(s, &mcp.Tool{
		Name:  "start_trigger",
		Title: "Start trigger",
		Description: "Start a stopped trigger (scheduler or lifecycle) again, so that it starts runs of its task, and return it with its new state. " +
			"A trigger created with create_entity is already started (RUNNING).",
		InputSchema: mustSchema[triggerInput](),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in triggerInput) (*mcp.CallToolResult, entity, error) {
		return t.act(ctx, "start trigger", trigger.Entity, ref{in.Key, in.Project, in.ID, in.Name}, func(ctx context.Context, env *environment.Env, w io.Writer, x target) error {
			return trigger.Run(ctx, env, w, x.id, runner.Options{Project: x.project, Name: x.name, Output: jsonOutput})
		})
	})

	addTool(s, &mcp.Tool{
		Name:        "stop_trigger",
		Title:       "Stop trigger",
		Description: "Stop a trigger, so that it starts no more runs, and return it with its new state. Runs it started are not stopped.",
		InputSchema: mustSchema[triggerInput](),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in triggerInput) (*mcp.CallToolResult, entity, error) {
		return t.act(ctx, "stop trigger", trigger.Entity, ref{in.Key, in.Project, in.ID, in.Name}, func(ctx context.Context, env *environment.Env, w io.Writer, x target) error {
			return trigger.Stop(ctx, env, w, x.id, stop.Options{Project: x.project, Name: x.name, Output: jsonOutput})
		})
	})
}

// runSchema is the schema of runInput for the entity called name, which the descriptions name.
func runSchema(name string) *jsonschema.Schema {
	schema := mustSchema[runInput]()
	for _, p := range schema.Properties {
		p.Description = strings.ReplaceAll(p.Description, "%s", name)
	}
	return schema
}

// start starts a run and returns it, or with in.Wait what came out of it.
func (t *tools) start(ctx context.Context, req *mcp.CallToolRequest, name string, run func(context.Context, *environment.Env, io.Writer, string, runner.Options) error, in runInput) (any, error) {
	x, err := resolve(name, true, ref{in.Key, in.Project, in.ID, in.Name})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Task) == "" {
		return nil, errors.New("task is required, e.g. python+job or job")
	}
	// the command overwrites these, so that a run can be started from the definition of another
	for _, k := range runner.Reserved {
		if _, ok := in.Spec[k]; ok {
			return nil, fmt.Errorf("spec must not set %q: the tool sets it", k)
		}
	}
	var timeout time.Duration
	if in.Wait {
		if timeout, err = waitTime(in.Timeout); err != nil {
			return nil, err
		}
	} else if in.Timeout != nil {
		return nil, errors.New("timeout_seconds applies only with wait")
	}
	definition := map[string]any{"spec": in.Spec}
	if in.RunName != "" {
		definition["name"] = in.RunName
	}
	if in.Metadata != nil {
		definition["metadata"] = in.Metadata
	}

	ctx, env, done, err := t.begin(ctx, t.callTimeout+timeout)
	if err != nil {
		return nil, err
	}
	defer done()
	created, err := callJSON[entity](func(w io.Writer) error {
		o := runner.Options{Project: x.project, Name: x.name, Task: in.Task, Object: definition, Output: jsonOutput}
		return run(ctx, env, w, x.id, o)
	})
	if err != nil {
		return nil, toolError("run "+name, err)
	}
	if !in.Wait {
		return created.shown(false), nil
	}
	out, err := t.follow(ctx, env, req, x.project, created.ID, timeout)
	if err != nil {
		return nil, fmt.Errorf("the run %s was started, but %w", created.Key, err)
	}
	return out, nil
}

// act performs a lifecycle action on the run or trigger r addresses, and returns it.
func (t *tools) act(ctx context.Context, what, name string, r ref, action func(context.Context, *environment.Env, io.Writer, target) error) (*mcp.CallToolResult, entity, error) {
	x, err := resolve(name, true, r)
	if err != nil {
		return nil, entity{}, err
	}
	ctx, env, done, err := t.begin(ctx, t.callTimeout)
	if err != nil {
		return nil, entity{}, err
	}
	defer done()
	e, err := callJSON[entity](func(w io.Writer) error { return action(ctx, env, w, x) })
	if err != nil {
		return nil, entity{}, toolError(what, err)
	}
	return nil, e.shown(false), nil
}

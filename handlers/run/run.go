// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package run is what `dhcli run <entity>` does: create a run of a function or a workflow, or
// perform the run action of an entity with a lifecycle (a trigger).
package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"dhcli/environment"
	"dhcli/handlers/get"
	"dhcli/input"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Action is the lifecycle action performed by Trigger.
const Action = "run"

// Options are the flags every run command takes.
type Options struct {
	Project string
	// Name runs the latest version with that name, instead of an id.
	Name string
	// Task is the kind of task to run, e.g. python+job, or only its action (job), which is
	// prefixed with the runtime of the function or workflow. Only for Execute.
	Task string
	// File is a run definition: its name, metadata and spec are used. Only for Execute.
	File string
	// Object is the run definition itself, instead of File.
	Object map[string]any
	// Wait waits until the run is done. Only for Execute's callers, as Waiting below.
	Wait    bool
	Waiting Waiting
	// Renew returns the environment with new credentials, for a wait that outlives the token.
	Renew  func() (*environment.Env, error)
	Output string
}

// Reserved are the fields of a run's spec that are set by dhcli or by Core, never by the user.
var Reserved = []string{"task", "function", "workflow", "local_execution"}

// Creator creates runs: the run entity service.
type Creator[R any] interface {
	Create(ctx context.Context, dto R) (R, error)
}

// Execute creates a run of the function or workflow with id, or the latest version named o.Name,
// for the task o.Task, and prints it; with o.Wait only in the short format, as the caller prints
// the outcome. field is the spec field that references the executable (function or workflow).
// Core finds the task of that kind for the executable, or creates it.
func Execute[E, R models.WithBase](ctx context.Context, w io.Writer, executables get.Getter[E], runs Creator[R], field, id string, o Options) (R, error) {
	var zero R
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return zero, err
	}
	if o.Task == "" {
		return zero, errors.New("a task is required: use -t, e.g. -t job")
	}
	e, err := get.Find(ctx, executables, id, o.Name)
	if err != nil {
		return zero, err
	}

	def, err := input.Object(o.File, o.Object)
	if err != nil {
		return zero, err
	}
	spec, _ := def["spec"].(map[string]any)
	if spec == nil {
		spec = map[string]any{}
	}
	task := TaskKind(e.GetKind(), o.Task)
	spec["task"] = task
	spec[field] = Reference(e)

	body := map[string]any{"kind": task + ":run", "project": e.GetProject(), "spec": spec}
	for _, k := range []string{"name", "metadata"} {
		if v, ok := def[k]; ok {
			body[k] = v
		}
	}
	created, err := start(ctx, runs, body)
	if err != nil {
		return zero, err
	}
	if o.Wait && f != output.Short {
		return created, nil // the outcome is printed instead
	}
	return created, output.Write(w, f, created, func(w io.Writer) error {
		return output.Done(w, "run", created, "created for "+task+" of "+e.GetName())
	})
}

// maxNames is how many names a run without one is tried with.
const maxNames = 5

// start creates the run. A DTO always sends a name, and Core refuses an empty one, but picks a name
// when it is the id, which is therefore sent as both. Core picks among few names, and refuses the
// one it picked when a run of another kind has it: then it is asked again.
func start[R any](ctx context.Context, runs Creator[R], body map[string]any) (R, error) {
	name, _ := body["name"].(string)
	for try := 1; ; try++ {
		var zero R
		if name == "" {
			id, err := input.NewID()
			if err != nil {
				return zero, err
			}
			body["id"], body["name"] = id, id
		}
		r, err := input.Convert[R](body)
		if err != nil {
			return zero, err
		}
		created, err := runs.Create(ctx, r)
		if err == nil || name != "" || try == maxNames || !nameTaken(err) {
			return created, err
		}
	}
}

func nameTaken(err error) bool {
	var e *core.Error
	return errors.As(err, &e) && (e.Status == http.StatusBadRequest || e.Status == http.StatusConflict) && strings.Contains(e.Message, "already exists")
}

// TaskKind returns the kind of task: task as is when it names a runtime (python+job), otherwise
// the runtime of the executable followed by task.
func TaskKind(runtime, task string) string {
	if strings.Contains(task, "+") {
		return task
	}
	return runtime + "+" + task
}

// Reference returns how a task references a function or workflow: kind://project/name:id.
func Reference(e models.WithBase) string {
	return fmt.Sprintf("%s://%s/%s:%s", e.GetKind(), e.GetProject(), e.GetName(), e.GetID())
}

// Performer performs lifecycle actions: a lifecycle manager.
type Performer[D any] interface {
	Perform(ctx context.Context, id, action string) (D, error)
}

// Trigger performs the run action on the entity with id, or the latest version named o.Name,
// and prints it.
func Trigger[D models.WithBase](ctx context.Context, w io.Writer, svc get.Getter[D], lc Performer[D], what, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	if o.Name != "" || id == "" {
		d, err := get.Find(ctx, svc, id, o.Name)
		if err != nil {
			return err
		}
		id = d.GetID()
	}
	d, err := lc.Perform(ctx, id, Action)
	if err != nil {
		return err
	}
	return output.Write(w, f, d, func(w io.Writer) error { return output.Done(w, what, d, "started") })
}

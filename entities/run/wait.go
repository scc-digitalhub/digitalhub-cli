// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"dhcli/environment"
	"dhcli/handlers/events"
	runlog "dhcli/handlers/log"
	runner "dhcli/handlers/run"
	"dhcli/output"
	"dhcli/storekey"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// outcomeLogLines is how many lines of the log an Outcome holds.
const outcomeLogLines = 50

// explainTimeout bounds reading the steps and the log of a run once the wait is over.
const explainTimeout = 30 * time.Second

// WaitOptions are the options of Wait.
type WaitOptions struct {
	Project string
	runner.Waiting
	// Renew, when set, returns the environment with new credentials when Core refuses the ones the
	// wait started with: a token may expire before the run is done.
	Renew  func() (*environment.Env, error)
	Output string
}

// reader reads a run, renewing the credentials once when they are refused.
type reader struct {
	env     *environment.Env
	project string
	renew   func() (*environment.Env, error)
}

func (r *reader) Get(ctx context.Context, id string) (Run, error) {
	d, err := New(r.env.Core(), r.project).Get(ctx, id)
	if core.StatusCode(err) != http.StatusUnauthorized || r.renew == nil {
		return d, err
	}
	type renewed struct {
		env *environment.Env
		err error
	}
	done := make(chan renewed, 1)
	go func() { // it takes no context
		env, err := r.renew()
		done <- renewed{env, err}
	}()
	select {
	case n := <-done:
		if n.err != nil {
			// not the refusal of Core itself: renewing may work at the next read
			return d, fmt.Errorf("core refused the credentials, and renewing them failed: %w", n.err)
		}
		r.env = n.env
		return New(r.env.Core(), r.project).Get(ctx, id)
	case <-ctx.Done():
		return d, ctx.Err()
	}
}

// Outcome is what came out of a run that was waited for.
type Outcome struct {
	Key     string       `json:"key"`
	ID      string       `json:"id"`
	Done    bool         `json:"done"`
	State   models.State `json:"state"`
	Message string       `json:"message,omitempty"`
	// Duration is the time from the creation of the run to its last change of state so far.
	Duration string `json:"duration,omitempty"`
	// Service is the service a run exposes (status.service), with its url.
	Service any `json:"service,omitempty"`
	// Outputs are the keys of what the run produced, by name (status.outputs).
	Outputs any `json:"outputs,omitempty"`
	// Steps are the runs a pipeline started, in order.
	Steps []Step `json:"steps,omitempty"`
	// Container is the one running the function's code, and Log the last lines of its log. Only
	// for a run that ended.
	Container string `json:"container,omitempty"`
	Log       string `json:"log,omitempty"`
}

// Step is a run started by a pipeline.
type Step struct {
	Key     string       `json:"key"`
	State   models.State `json:"state"`
	Message string       `json:"message,omitempty"`
}

// Wait waits for the run with id and prints its Outcome: `dhcli wait`. It fails when the run did
// not succeed, or is not done when o.Timeout expires; the run goes on in that case, as when the
// wait is interrupted.
func Wait(ctx context.Context, env *environment.Env, w io.Writer, id string, o WaitOptions) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	if o.Timeout < 0 {
		return errors.New("--timeout can not be negative")
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	out, err := Follow(ctx, env, id, o)
	if err != nil {
		if ctx.Err() != nil && out.State != "" {
			return fmt.Errorf("stopped waiting: run %s goes on, state %s", id, out.State)
		}
		return err
	}
	if err := output.Write(w, f, out, func(w io.Writer) error { return describe(w, out) }); err != nil {
		return err
	}
	switch {
	case !out.Done:
		return fmt.Errorf("run %s is not done after %s, state %s: it goes on", id, o.Timeout, out.State)
	case out.State == models.StateCompleted, out.State == models.StateRunning:
		return nil
	case out.Message != "":
		return fmt.Errorf("run %s ended in %s: %s", id, out.State, out.Message)
	}
	return fmt.Errorf("run %s ended in %s", id, out.State)
}

// Follow waits for the run with id, as the handler does, and returns its Outcome.
func Follow(ctx context.Context, env *environment.Env, id string, o WaitOptions) (Outcome, error) {
	project, err := environment.Project(o.Project)
	if err != nil {
		return Outcome{}, err
	}
	if o.Watch == nil {
		o.Watch = func(ctx context.Context, changed func()) error {
			return events.Stream(ctx, env, events.Destination(project, Resource, id), changed, func([]byte) { changed() })
		}
	}
	reads := &reader{env: env, project: project, renew: o.Renew}
	end, err := runner.Wait(ctx, reads, id, o.Waiting)
	r := end.Last
	out := Outcome{
		Key: r.Key, ID: id, Done: end.Done, State: end.State, Message: runner.Message(r),
		Duration: duration(r), Service: r.Status["service"], Outputs: r.Status["outputs"],
	}
	if err != nil {
		return out, err
	}
	// what follows explains the outcome: without it, the outcome still stands
	more, cancel := context.WithTimeout(ctx, explainTimeout)
	defer cancel()
	if runner.TaskAction(r.Kind) == "pipeline" {
		out.Steps, _ = steps(more, New(reads.env.Core(), project), r)
	}
	if end.Done && end.State != models.StateDeleted && end.State != models.StateRunning {
		if list, err := Logs(more, reads.env, project, id); err == nil && len(list) > 0 {
			if l, err := runlog.Pick(list, "", Entity, id); err == nil {
				out.Container, out.Log = runlog.Name(l), runlog.Tail(string(l.Content), outcomeLogLines)
			}
		}
	}
	return out, nil
}

// duration is the time from the creation of r to its last transition (status.transitions), "" when
// Core gives none.
func duration(r Run) string {
	created, err := time.Parse(time.RFC3339, output.Meta(r, "created"))
	if err != nil {
		return ""
	}
	var last time.Time
	transitions, _ := r.Status["transitions"].([]any)
	for _, x := range transitions {
		m, _ := x.(map[string]any)
		s, _ := m["time"].(string)
		if t, err := time.Parse(time.RFC3339, s); err == nil && t.After(last) {
			last = t
		}
	}
	if last.Before(created) {
		return ""
	}
	return last.Sub(created).Round(time.Second).String()
}

// steps returns the runs the pipeline run started: those related to it by step_of, created after
// it.
func steps(ctx context.Context, c Client, pipeline Run) ([]Step, error) {
	since, _ := time.Parse(time.RFC3339, output.Meta(pipeline, "created"))
	var out []Step
	page := core.Pageable{Size: 100, Sort: []string{"created,desc"}}
	for {
		p, err := c.Search(ctx, nil, page)
		if err != nil {
			return nil, err
		}
		for _, r := range p.Content {
			if r.ID == pipeline.ID || createdBefore(r, since) {
				slices.Reverse(out)
				return out, nil
			}
			if stepOf(r, pipeline.ID) {
				out = append(out, Step{Key: r.Key, State: r.State(), Message: runner.Message(r)})
			}
		}
		if !p.HasNext() {
			slices.Reverse(out)
			return out, nil
		}
		page = page.Next()
	}
}

func createdBefore(r Run, since time.Time) bool {
	if since.IsZero() {
		return false
	}
	t, err := time.Parse(time.RFC3339, output.Meta(r, "created"))
	return err == nil && t.Before(since)
}

func stepOf(r Run, pipelineID string) bool {
	relationships, _ := r.Metadata["relationships"].([]any)
	for _, x := range relationships {
		m, _ := x.(map[string]any)
		dest, _ := m["dest"].(string)
		if m["type"] != "step_of" {
			continue
		}
		if k, err := storekey.Parse(dest); err == nil && k.ID == pipelineID {
			return true
		}
	}
	return false
}

func describe(w io.Writer, out Outcome) error {
	line := fmt.Sprintf("run %s: %s", out.ID, out.State)
	if out.Duration != "" {
		line += " after " + out.Duration
	}
	if _, err := fmt.Fprintln(w, line); err != nil {
		return err
	}
	if svc, ok := out.Service.(map[string]any); ok && svc["url"] != nil && out.State == models.StateRunning {
		if _, err := fmt.Fprintf(w, "service: %v\n", svc["url"]); err != nil {
			return err
		}
	}
	if outputs, ok := out.Outputs.(map[string]any); ok && len(outputs) > 0 {
		names := make([]string, 0, len(outputs))
		for n := range outputs {
			names = append(names, n)
		}
		slices.Sort(names)
		for _, n := range names {
			if _, err := fmt.Fprintf(w, "output %s: %v\n", n, outputs[n]); err != nil {
				return err
			}
		}
	}
	for _, s := range out.Steps {
		if _, err := fmt.Fprintf(w, "step %s: %s\n", s.Key, s.State); err != nil {
			return err
		}
	}
	if out.State == models.StateError && out.Log != "" {
		_, err := fmt.Fprintf(w, "last lines of the log of %s:\n%s", out.Container, out.Log)
		return err
	}
	return nil
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dhcli/entities/run"
	"dhcli/environment"
	runner "dhcli/handlers/run"
	"dhcli/internal/corestub"
)

// TestWaitSurvivesBadReads answers one read after the other with the given statuses, then COMPLETED.
func TestWaitSurvivesBadReads(t *testing.T) {
	for name, c := range map[string]struct {
		statuses []int
		want     string
		renewals int32
	}{
		"token expired": {[]int{200, 401, 200}, "", 1},
		"bad gateway":   {[]int{200, 502, 502, 503}, "", 0},
		"down for good": {append([]int{200}, slices.Repeat([]int{502}, 500)...), "it goes on", 0},
		"forbidden":     {[]int{200, 403}, "it goes on", 0},
		"never there":   {[]int{404}, "run r1: ", 0},
	} {
		t.Run(name, func(t *testing.T) {
			stub, env := corestub.Env(t)
			var n, renewed atomic.Int32
			stub.Handle("GET", "/-/p1/runs/r1", func(w http.ResponseWriter, _ *http.Request) {
				i := int(n.Add(1)) - 1
				state, status := "COMPLETED", 200
				if i < len(c.statuses) {
					state, status = "RUNNING", c.statuses[i]
				}
				w.WriteHeader(status)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "r1", "kind": "python+job:run", "status": map[string]any{"state": state}})
			})
			var out bytes.Buffer
			err := run.Wait(context.Background(), env, &out, "r1", run.WaitOptions{Project: "p1",
				Waiting: runner.Waiting{Interval: 5 * time.Millisecond, Patience: 300 * time.Millisecond, Watch: func(context.Context, func()) error { return nil }},
				Renew:   func() (*environment.Env, error) { renewed.Add(1); return env, nil }})
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("error %v, want %q", err, c.want)
			}
			if renewed.Load() != c.renewals {
				t.Errorf("renewed %d times, want %d", renewed.Load(), c.renewals)
			}
		})
	}
}

func TestWaitTriesToRenewAgain(t *testing.T) {
	stub, env := corestub.Env(t)
	var n, renewed atomic.Int32
	stub.Handle("GET", "/-/p1/runs/r1", func(w http.ResponseWriter, _ *http.Request) {
		state := "RUNNING"
		switch {
		case n.Add(1) > 1 && renewed.Load() < 3:
			w.WriteHeader(401)
		case renewed.Load() >= 3:
			state = "COMPLETED"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "r1", "kind": "python+job:run", "status": map[string]any{"state": state}})
	})
	err := run.Wait(context.Background(), env, &bytes.Buffer{}, "r1", run.WaitOptions{Project: "p1",
		Waiting: runner.Waiting{Interval: 5 * time.Millisecond, Watch: func(context.Context, func()) error { return nil }},
		Renew: func() (*environment.Env, error) {
			if renewed.Add(1) < 3 {
				return nil, errors.New("connection refused")
			}
			return env, nil
		}})
	if err != nil {
		t.Error(err)
	}
}

// TestFollowFindsEveryStep checks the steps of a pipeline whose times have a fraction of a second
// only when it is not zero: as text, 05.1Z comes before 05Z.
func TestFollowFindsEveryStep(t *testing.T) {
	stub, env := corestub.Env(t)
	step := []any{map[string]any{"type": "step_of", "dest": "store://p1/run/hera+pipeline:run/pipe:pipe"}}
	seed := func(id, created string, relationships []any) {
		stub.Seed("/-/p1/runs", map[string]any{"id": id, "name": id, "kind": "python+job:run", "status": map[string]any{"state": "COMPLETED"},
			"metadata": map[string]any{"created": created, "relationships": relationships}})
	}
	seed("before", "2026-01-01T00:00:04.9Z", step)
	stub.Seed("/-/p1/runs", map[string]any{"id": "pipe", "name": "pipe", "kind": "hera+pipeline:run", "status": map[string]any{"state": "COMPLETED"},
		"metadata": map[string]any{"created": "2026-01-01T00:00:05Z"}})
	seed("one", "2026-01-01T00:00:05.1Z", step)
	seed("other", "2026-01-01T00:00:05.2Z", nil)
	seed("two", "2026-01-01T00:00:06Z", step)
	out, err := run.Follow(context.Background(), env, "pipe", run.WaitOptions{Project: "p1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Steps) != 2 || !strings.Contains(out.Steps[0].Key, "one") || !strings.Contains(out.Steps[1].Key, "two") {
		t.Errorf("steps %v, want one and two", out.Steps)
	}
}

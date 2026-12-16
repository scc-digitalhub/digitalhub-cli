// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"encoding/json"
	"strings"
	"testing"

	"dhcli/internal/corestub"
)

func TestWaitRun(t *testing.T) {
	for _, c := range []struct {
		kind, state, message string
		service              any
		err, out             string
	}{
		{"python+job:run", "COMPLETED", "", nil, "", "COMPLETED"},
		{"python+job:run", "ERROR", "boom", nil, "ended in ERROR: boom", "ERROR"},
		{"python+job:run", "STOPPED", "", nil, "ended in STOPPED", "STOPPED"},
		{"python+serve:run", "RUNNING", "", map[string]any{"url": "svc:8080"}, "", "service: svc:8080"},
		{"container+deploy:run", "RUNNING", "", nil, "", "RUNNING"},
		{"python+serve:run", "RUNNING", "", nil, "is not done after 50ms, state RUNNING: it goes on", "RUNNING"},
		{"python+job:run", "RUNNING", "", nil, "is not done after 50ms", "RUNNING"},
	} {
		stub := corestub.New(t)
		status := map[string]any{"state": c.state, "message": c.message}
		if c.service != nil {
			status["service"] = c.service
		}
		stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": c.kind, "status": status})
		out, err := dhcli(t, stub, "wait", "run", "id1", "-p", "p1", "--timeout", "50ms")
		if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s %s: error %v, want %q", c.kind, c.state, err, c.err)
		}
		if !strings.Contains(out, c.out) {
			t.Errorf("%s %s: output %q, want %q", c.kind, c.state, out, c.out)
		}
	}
}

// TestRunWait checks that run --wait prints only the outcome as JSON, with the key of the run.
func TestRunWait(t *testing.T) {
	stub := corestub.New(t)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	out, err := dhcli(t, stub, "run", "function", "-n", "f", "-t", "job", "-p", "p1", "--wait", "--timeout", "50ms", "-o", "json")
	var outcome struct {
		Key  string
		Done bool
	}
	// the progress before and the error after it are on stderr, which dhcli returns too
	if jerr := json.NewDecoder(strings.NewReader(out[strings.Index(out, "{"):])).Decode(&outcome); jerr != nil || outcome.Key == "" || outcome.Done {
		t.Errorf("output %q (%v), want first the outcome, not done", out, jerr)
	}
	if err == nil {
		t.Error("a run that is not done in time is no success")
	}
	if _, err := dhcli(t, stub, "run", "function", "-n", "f", "-t", "job", "-p", "p1", "--timeout", "1s"); err == nil || !strings.Contains(err.Error(), "only with --wait") {
		t.Errorf("--timeout alone: %v", err)
	}
}

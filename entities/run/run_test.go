// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"dhcli/entities/run"
	runlog "dhcli/handlers/log"
	"dhcli/handlers/resume"
	"dhcli/handlers/stop"
	"dhcli/internal/corestub"
)

const base = "/-/p1/runs"

func TestStopAndResume(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed(base, map[string]any{"name": "r", "kind": "python+job:run", "status": map[string]any{"state": "RUNNING"}})

	var out bytes.Buffer
	if err := run.Stop(context.Background(), env, &out, "id1", stop.Options{Project: "p1", Output: "json"}); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got["status"].(map[string]any)["state"] != "STOPPED" {
		t.Errorf("stop: %v %s", err, out.String())
	}

	out.Reset()
	if err := run.Resume(context.Background(), env, &out, "id1", resume.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	if p := stub.Last("POST").Path; p != base+"/id1/resume" || out.String() != "run r (id1): resumed, state RUNNING\n" {
		t.Errorf("resume: %s %q", p, out.String())
	}
}

func TestLog(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Handle("GET", base+"/id1/logs", func(w http.ResponseWriter, _ *http.Request) {
		// content is base64, as Core sends it
		_, _ = w.Write([]byte(`[{"id":"x","run":"id1","extensions":{"pod":"p","container":"c"},"content":"aGVsbG8K"}]`))
	})
	var out bytes.Buffer
	if err := run.Log(context.Background(), env, &out, &bytes.Buffer{}, "id1", runlog.Options{Project: "p1", Container: "c"}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "hello\n" {
		t.Errorf("printed %q", out.String())
	}
}

func TestServingSelect(t *testing.T) {
	stub, env := corestub.Env(t)
	ctx := context.Background()
	stub.Seed("/-/p1/functions", map[string]any{"name": "app", "kind": "python"})
	serve := func(name, state string) map[string]any {
		return stub.Seed(base, map[string]any{
			"name": name, "kind": "python+serve:run",
			"spec":   map[string]any{"task": "python+serve://p1/t1", "function": "python://p1/app:id1"},
			"status": map[string]any{"state": state, "service": map[string]any{"url": "app." + name + ".svc:8080"}},
		})
	}
	serve("old", "RUNNING")
	serve("stopped", "STOPPED")
	latest := serve("new", "RUNNING")

	var errw bytes.Buffer
	id, err := run.Serving{Function: "app"}.Select(ctx, env, &errw, "p1")
	if err != nil || id != latest["id"] {
		t.Fatalf("by function: %v %v", id, err)
	}
	if q := stub.Last("GET").Query; q.Get("function") != "python://p1/app" || q.Get("sort") != "created,desc" {
		t.Errorf("query %v", q)
	}
	if !strings.Contains(errw.String(), "Using run "+id) {
		t.Errorf("notice %q", errw.String())
	}
	if id, err := (run.Serving{Name: "old"}).Select(ctx, env, &errw, "p1"); err != nil || id != "id2" {
		t.Errorf("by name: %v %v", id, err)
	}
	if _, err := (run.Serving{Name: "stopped"}).Select(ctx, env, &errw, "p1"); err == nil {
		t.Error("a stopped run must not be selected")
	}
	if _, err := (run.Serving{ID: "x", Name: "y"}).Select(ctx, env, &errw, "p1"); err == nil {
		t.Error("two selectors must fail")
	}

	u, err := run.ServiceResolver(env, "p1", id)(ctx)
	if err != nil || u != "app.new.svc:8080" {
		t.Errorf("service %q %v", u, err)
	}
}

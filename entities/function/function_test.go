// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package function_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dhcli/entities/function"
	"dhcli/handlers/run"
	"dhcli/internal/corestub"
)

func TestRunByName(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	file := filepath.Join(t.TempDir(), "run.yaml")
	def := "name: r1\nmetadata:\n  labels: [x]\nspec:\n  parameters:\n    n: 1\n  task: ignored\nextensions:\n  - kind: envoygw\n"
	if err := os.WriteFile(file, []byte(def), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	o := run.Options{Project: "p1", Name: "f", Task: "job", File: file}
	if err := function.Run(context.Background(), env, &out, "", o); err != nil {
		t.Fatal(err)
	}
	post := stub.Last("POST")
	if post.Path != "/-/p1/runs" {
		t.Fatalf("posted to %s", post.Path)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(post.Body), &sent)
	spec := sent["spec"].(map[string]any)
	if sent["kind"] != "python+job:run" || sent["project"] != "p1" || sent["name"] != "r1" {
		t.Errorf("sent %v", sent)
	}
	if spec["task"] != "python+job" || spec["function"] != "python://p1/f:id2" || spec["parameters"] == nil {
		t.Errorf("spec %v", spec)
	}
	if ext, _ := sent["extensions"].([]any); len(ext) != 1 {
		t.Errorf("extensions %v", sent["extensions"])
	}
	if !strings.Contains(out.String(), "python+job of f") {
		t.Errorf("output %q", out.String())
	}
}

func TestRunRequiresTask(t *testing.T) {
	_, env := corestub.Env(t)
	if err := function.Run(context.Background(), env, &bytes.Buffer{}, "id1", run.Options{Project: "p1"}); err == nil {
		t.Error("a run without a task must fail")
	}
}

func TestTaskKind(t *testing.T) {
	for in, want := range map[string]string{"job": "python+job", "python+serve": "python+serve", "dbt+transform": "dbt+transform"} {
		if got := run.TaskKind("python", in); got != want {
			t.Errorf("TaskKind(python, %s) = %s, want %s", in, got, want)
		}
	}
}

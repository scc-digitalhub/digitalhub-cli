// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dhcli/entities/artifact"
	"dhcli/environment"
	"dhcli/handlers/create"
	del "dhcli/handlers/delete"
	"dhcli/handlers/get"
	"dhcli/handlers/list"
	"dhcli/handlers/update"
	"dhcli/internal/corestub"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
)

const base = "/-/p1/artifacts"

func setup(t *testing.T) (*corestub.Server, *environment.Env) { return corestub.Env(t) }

func TestCreateFromFlags(t *testing.T) {
	stub, env := setup(t)
	var out bytes.Buffer
	o := create.Options{Project: "p1", Name: "a1", Description: "first", Labels: []string{"x", "y"}}
	if err := artifact.Create(context.Background(), env, &out, o, "s3://b/k/f.csv", false); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(stub.Last("POST").Body), &sent); err != nil {
		t.Fatal(err)
	}
	if stub.Last("POST").Path != base || sent["kind"] != "artifact" || sent["name"] != "a1" || sent["project"] != "p1" {
		t.Errorf("sent %s %v", stub.Last("POST").Path, sent)
	}
	meta := sent["metadata"].(map[string]any)
	if meta["description"] != "first" || len(meta["labels"].([]any)) != 2 {
		t.Errorf("metadata %v", meta)
	}
	if sent["spec"].(map[string]any)["path"] != "s3://b/k/f.csv" {
		t.Errorf("spec %v", sent["spec"])
	}
	if !strings.Contains(out.String(), "a1") || !strings.Contains(out.String(), "id1") {
		t.Errorf("output %q", out.String())
	}
}

func TestCreateFromFileOverriddenByFlags(t *testing.T) {
	stub, env := setup(t)
	file := filepath.Join(t.TempDir(), "a.yaml")
	yaml := "id: old\nname: fromfile\nkind: artifact\nuser: someone\nspec:\n  path: s3://b/x\n"
	if err := os.WriteFile(file, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	o := create.Options{Project: "p1", File: file, Name: "fromflag", ResetID: true}
	if err := artifact.Create(context.Background(), env, &bytes.Buffer{}, o, "", false); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	if sent["name"] != "fromflag" || sent["id"] != nil || sent["user"] != nil {
		t.Errorf("sent %v", sent)
	}
	if sent["spec"].(map[string]any)["path"] != "s3://b/x" {
		t.Errorf("spec %v", sent["spec"])
	}
}

func TestCreateReady(t *testing.T) {
	stub, env := setup(t)
	o := create.Options{Project: "p1", Name: "a1"}
	if err := artifact.Create(context.Background(), env, &bytes.Buffer{}, o, "s3://b/k/f.csv", true); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	if st, _ := sent["status"].(map[string]any); st["state"] != "READY" {
		t.Errorf("status %v", sent["status"])
	}
}

func TestCreateRequiresProject(t *testing.T) {
	_, env := setup(t)
	t.Setenv(environment.ProjectVariable, "")
	err := artifact.Create(context.Background(), env, &bytes.Buffer{}, create.Options{Name: "a"}, "", false)
	if err == nil || !strings.Contains(err.Error(), "project") {
		t.Fatalf("err = %v", err)
	}
}

func TestGetByIDAndByName(t *testing.T) {
	stub, env := setup(t)
	stub.Seed(base, map[string]any{"name": "a1", "kind": "artifact"})
	latest := stub.Seed(base, map[string]any{"name": "a1", "kind": "artifact"})

	var out bytes.Buffer
	if err := artifact.Get(context.Background(), env, &out, "id1", get.Options{Project: "p1", Output: "json"}); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got["id"] != "id1" {
		t.Errorf("by id: %v %s", err, out.String())
	}

	out.Reset()
	if err := artifact.Get(context.Background(), env, &out, "", get.Options{Project: "p1", Name: "a1", Output: "json"}); err != nil {
		t.Fatal(err)
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got["id"] != latest["id"] {
		t.Errorf("by name: %v %s", err, out.String())
	}

	if err := artifact.Get(context.Background(), env, &out, "nope", get.Options{Project: "p1"}); !core.IsNotFound(err) {
		t.Errorf("missing: %v", err)
	}
}

func TestList(t *testing.T) {
	stub, env := setup(t)
	stub.Seed(base, map[string]any{"name": "a1", "kind": "artifact"})
	stub.Seed(base, map[string]any{"name": "a1", "kind": "artifact"})
	stub.Seed(base, map[string]any{"name": "a2", "kind": "artifact", "status": map[string]any{"state": "READY"}})

	var out bytes.Buffer
	if err := artifact.List(context.Background(), env, &out, list.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "NAME") {
		t.Errorf("latest versions:\n%s", out.String())
	}

	out.Reset()
	if err := artifact.List(context.Background(), env, &out, list.Options{Project: "p1", Name: "a1"}); err != nil {
		t.Fatal(err)
	}
	if n := len(strings.Split(strings.TrimSpace(out.String()), "\n")); n != 3 {
		t.Errorf("versions of a1:\n%s", out.String())
	}
	if q := stub.Last("GET").Query; q.Get("versions") != "all" || q.Get("name") != "a1" {
		t.Errorf("query %v", q)
	}

	out.Reset()
	if err := artifact.List(context.Background(), env, &out, list.Options{Project: "p1", State: "READY", Output: "json"}); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got[0]["name"] != "a2" {
		t.Errorf("by state: %v %s", err, out.String())
	}
}

func TestUpdate(t *testing.T) {
	stub, env := setup(t)
	stub.Seed(base, map[string]any{"name": "a1", "kind": "artifact"})
	file := filepath.Join(t.TempDir(), "a.json")
	if err := os.WriteFile(file, []byte(`{"name":"a1","kind":"artifact","metadata":{"description":"new"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := artifact.Update(context.Background(), env, &bytes.Buffer{}, "id1", update.Options{Project: "p1", File: file}); err != nil {
		t.Fatal(err)
	}
	put := stub.Last("PUT")
	if put.Path != base+"/id1" || !strings.Contains(put.Body, `"description":"new"`) || !strings.Contains(put.Body, `"id":"id1"`) {
		t.Errorf("put %s %s", put.Path, put.Body)
	}

	if err := os.WriteFile(file, []byte(`{"id":"other","name":"a1","kind":"artifact"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := artifact.Update(context.Background(), env, &bytes.Buffer{}, "id1", update.Options{Project: "p1", File: file}); err == nil {
		t.Error("an id in the file other than the argument must fail")
	}
}

func TestDelete(t *testing.T) {
	stub, env := setup(t)
	stub.Seed(base, map[string]any{"name": "a1", "kind": "artifact"})
	stub.Seed(base, map[string]any{"name": "a2", "kind": "artifact"})

	var out bytes.Buffer
	if err := artifact.Delete(context.Background(), env, strings.NewReader("n\n"), &out, "id1", del.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	if len(stub.Objects(base)) != 2 || !strings.Contains(out.String(), "Cancelled") {
		t.Errorf("declined: %d left, %q", len(stub.Objects(base)), out.String())
	}

	if err := artifact.Delete(context.Background(), env, strings.NewReader("\n"), &out, "id1", del.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	if err := artifact.Delete(context.Background(), env, nil, &out, "", del.Options{Project: "p1", Name: "a2", Yes: true}); err != nil {
		t.Fatal(err)
	}
	if left := stub.Objects(base); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

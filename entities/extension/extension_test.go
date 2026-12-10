// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package extension_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"dhcli/entities/extension"
	"dhcli/handlers/create"
	del "dhcli/handlers/delete"
	"dhcli/handlers/get"
	"dhcli/handlers/list"
	"dhcli/internal/corestub"
)

const byID = "/-/p1/extensions"

// parentRoutes answers the extension routes of parent as Core does, storing under byID.
func parentRoutes(stub *corestub.Server, parentPath, parentKey string) {
	stub.Handle("POST", parentPath+"/extensions", func(w http.ResponseWriter, r *http.Request) {
		var ext map[string]any
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &ext)
		ext["parent"] = parentKey
		_ = json.NewEncoder(w).Encode(stub.Seed(byID, ext))
	})
	stub.Handle("GET", parentPath+"/extensions", func(w http.ResponseWriter, _ *http.Request) {
		var out []map[string]any
		for _, e := range stub.Objects(byID) {
			if e["parent"] == parentKey {
				out = append(out, e)
			}
		}
		_ = json.NewEncoder(w).Encode(out)
	})
}

func TestLifecycle(t *testing.T) {
	stub, env := corestub.Env(t)
	ctx := context.Background()
	parentRoutes(stub, "/-/p1/artifacts/a1", "artifact://p1/a1")
	parentRoutes(stub, "/projects/p1", "project://p1")

	var out bytes.Buffer
	if err := extension.Create(ctx, env, &out, "artifacts", "a1", create.Options{Project: "p1", Name: "notes", Kind: "note"}); err != nil {
		t.Fatal(err)
	}
	if err := extension.Create(ctx, env, &out, "project", "p1", create.Options{Name: "cfg", Kind: "config"}); err != nil {
		t.Fatal(err)
	}
	if post := stub.Last("POST"); post.Path != "/projects/p1/extensions" || !strings.Contains(post.Body, `"project":"p1"`) {
		t.Errorf("project parent: %s %s", post.Path, post.Body)
	}

	out.Reset()
	if err := extension.List(ctx, env, &out, "artifact", "a1", list.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 2 || !strings.Contains(lines[1], "artifact://p1/a1") {
		t.Errorf("list:\n%s", out.String())
	}

	out.Reset()
	if err := extension.Get(ctx, env, &out, "id1", get.Options{Project: "p1", Output: "json"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"name": "notes"`) {
		t.Errorf("get: %s", out.String())
	}
	if err := extension.Delete(ctx, env, nil, &out, "id1", del.Options{Project: "p1", Yes: true}); err != nil {
		t.Fatal(err)
	}
	if n := len(stub.Objects(byID)); n != 1 {
		t.Errorf("%d extensions left", n)
	}

	if err := extension.List(ctx, env, &out, "trigger", "t1", list.Options{Project: "p1"}); err == nil || !strings.Contains(err.Error(), "artifact, containerimage") {
		t.Errorf("unknown parent: %v", err)
	}
}

func TestCreateRefusesTakenID(t *testing.T) {
	stub, env := corestub.Env(t)
	ctx := context.Background()
	parentRoutes(stub, "/-/p1/artifacts/a1", "artifact://p1/a1")
	stub.Seed(byID, map[string]any{"id": "x1", "name": "notes", "kind": "note", "parent": "artifact://p1/a1"})

	file := t.TempDir() + "/ext.yaml"
	if err := os.WriteFile(file, []byte("id: x1\nname: other\nkind: note\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := extension.Create(ctx, env, &out, "artifact", "a1", create.Options{Project: "p1", File: file})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("taken id: %v", err)
	}
	if post := stub.Last("POST"); post.Path != "" {
		t.Errorf("posted: %s %s", post.Path, post.Body)
	}

	if err := os.WriteFile(file, []byte("id: x2\nname: other\nkind: note\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := extension.Create(ctx, env, &out, "artifact", "a1", create.Options{Project: "p1", File: file}); err != nil {
		t.Fatalf("free id: %v", err)
	}
}

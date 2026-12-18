// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dhcli/entities/secret"
	"dhcli/handlers/create"
	del "dhcli/handlers/delete"
	"dhcli/handlers/get"
	"dhcli/handlers/list"
	"dhcli/handlers/update"
	"dhcli/internal/corestub"
)

const (
	base = "/-/p1/secrets"
	data = base + "/data"
)

// values is a provider behind the stub's /data: it stores what is PUT and answers reads.
func values(stub *corestub.Server, stored map[string]string) {
	stub.Handle("PUT", data, func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		for k, v := range in {
			stored[k] = v
		}
	})
	stub.Handle("GET", data, func(w http.ResponseWriter, r *http.Request) {
		out := map[string]string{}
		for _, k := range r.URL.Query()["keys"] {
			if v, ok := stored[k]; ok {
				out[k] = v
			}
		}
		_ = json.NewEncoder(w).Encode(out)
	})
}

func calls(stub *corestub.Server, method, path string) int {
	n := 0
	for _, r := range stub.Requests {
		if r.Method == method && r.Path == path {
			n++
		}
	}
	return n
}

func TestCreateWithValue(t *testing.T) {
	stub, env := corestub.Env(t)
	stored := map[string]string{}
	values(stub, stored)

	var out bytes.Buffer
	o := create.Options{Project: "p1", Name: "tok"}
	if err := secret.Create(context.Background(), env, strings.NewReader("s3cr3t\n"), &out, o, secret.Value{Stdin: true}); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	spec, _ := sent["spec"].(map[string]any)
	if sent["kind"] != "secret" || spec["path"] != "secret://tok" || spec["provider"] != "kubernetes" {
		t.Errorf("sent %v", sent)
	}
	if stored["tok"] != "s3cr3t" {
		t.Errorf("stored %v", stored)
	}
	if !strings.Contains(out.String(), "secret tok (id1): created") || strings.Contains(out.String(), "s3cr3t") {
		t.Errorf("output %q", out.String())
	}
}

func TestCreateWithoutValue(t *testing.T) {
	stub, env := corestub.Env(t)
	if err := secret.Create(context.Background(), env, nil, &bytes.Buffer{}, create.Options{Project: "p1", Name: "tok"}, secret.Value{}); err != nil {
		t.Fatal(err)
	}
	if calls(stub, "PUT", data) != 0 || len(stub.Objects(base)) != 1 {
		t.Errorf("requests %v", stub.Requests)
	}
}

func TestCreateRemovesSecretWhenValueFails(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Handle("PUT", data, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"status":400,"message":"missing secrets for tok"}`)
	})
	v := secret.Value{Literal: "x", LiteralSet: true}
	err := secret.Create(context.Background(), env, nil, &bytes.Buffer{}, create.Options{Project: "p1", Name: "tok"}, v)
	if err == nil || !strings.Contains(err.Error(), "the secret was removed") || !strings.Contains(err.Error(), "missing secrets for tok") {
		t.Errorf("error %v", err)
	}
	if left := stub.Objects(base); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestCreateRefusesPathOfAnotherName(t *testing.T) {
	stub, env := corestub.Env(t)
	file := filepath.Join(t.TempDir(), "s.yaml")
	if err := os.WriteFile(file, []byte("name: tok\nspec:\n  path: secret://other\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := secret.Create(context.Background(), env, nil, &bytes.Buffer{}, create.Options{Project: "p1", File: file}, secret.Value{})
	if err == nil || !strings.Contains(err.Error(), "spec.path must be secret://tok") {
		t.Errorf("error %v", err)
	}
	if calls(stub, "POST", base) != 0 {
		t.Error("nothing must be created")
	}
}

func TestValueSources(t *testing.T) {
	file := filepath.Join(t.TempDir(), "v")
	if err := os.WriteFile(file, []byte("line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		v     secret.Value
		stdin string
		want  string
		set   bool
		err   string
	}{
		{name: "none"},
		{name: "literal", v: secret.Value{Literal: "a", LiteralSet: true}, want: "a", set: true},
		{name: "file as it is", v: secret.Value{File: file}, want: "line\n", set: true},
		{name: "stdin trimmed", v: secret.Value{Stdin: true}, stdin: "b\r\n", want: "b", set: true},
		{name: "two sources", v: secret.Value{Literal: "a", LiteralSet: true, Stdin: true}, err: "only one"},
		{name: "empty literal", v: secret.Value{LiteralSet: true}, err: "empty"},
		{name: "empty stdin", v: secret.Value{Stdin: true}, stdin: "\n", err: "empty"},
	}
	for _, c := range cases {
		got, set, err := c.v.Read(strings.NewReader(c.stdin))
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: error %v", c.name, err)
			}
			continue
		}
		if err != nil || got != c.want || set != c.set {
			t.Errorf("%s: %q %v %v", c.name, got, set, err)
		}
	}
}

func TestGet(t *testing.T) {
	stub, env := corestub.Env(t)
	values(stub, map[string]string{"tok": "v1"})
	stub.Seed(base, map[string]any{"name": "other", "kind": "secret"})
	stub.Seed(base, map[string]any{"name": "tok", "kind": "secret"})
	ctx := context.Background()

	var out bytes.Buffer
	if err := secret.Get(ctx, env, &out, "", get.Options{Project: "p1", Name: "tok", Output: "json"}, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"id": "id2"`) || strings.Contains(out.String(), "v1") || calls(stub, "GET", data) != 0 {
		t.Errorf("without --show-value: %s", out.String())
	}

	out.Reset()
	if err := secret.Get(ctx, env, &out, "id2", get.Options{Project: "p1", Output: "json"}, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"value": "v1"`) || !strings.Contains(out.String(), `"name": "tok"`) {
		t.Errorf("--show-value json: %s", out.String())
	}

	out.Reset()
	if err := secret.Get(ctx, env, &out, "id2", get.Options{Project: "p1"}, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Value:") || !strings.Contains(out.String(), "v1") {
		t.Errorf("--show-value short: %s", out.String())
	}

	if err := secret.Get(ctx, env, &out, "id1", get.Options{Project: "p1"}, true); err == nil || !strings.Contains(err.Error(), "no value for secret other") {
		t.Errorf("no value: %v", err)
	}
	if err := secret.Get(ctx, env, &out, "", get.Options{Project: "p1", Name: "nope"}, false); err == nil || !strings.Contains(err.Error(), `no secret named "nope"`) {
		t.Errorf("unknown name: %v", err)
	}
}

// The argument is an id, read with Core's get, or else a name, as list shows them.
func TestGetByNameOrID(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed(base, map[string]any{"name": "tok", "kind": "secret"})
	stub.Seed(base, map[string]any{"name": "id1", "kind": "secret"})
	ctx := context.Background()

	for ref, want := range map[string]string{"tok": `"id": "id1"`, "id2": `"name": "id1"`, "id1": `"name": "tok"`} {
		var out bytes.Buffer
		if err := secret.Get(ctx, env, &out, ref, get.Options{Project: "p1", Output: "json"}, false); err != nil {
			t.Fatal(ref, err)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("%s: %s", ref, out.String())
		}
	}
	var out bytes.Buffer
	if n := calls(stub, "GET", base+"/tok"); n != 1 {
		t.Errorf("tok read as an id %d times, want 1", n)
	}
	if err := secret.Get(ctx, env, &out, "nope", get.Options{Project: "p1"}, false); err == nil || !strings.Contains(err.Error(), `no secret with id or name "nope"`) {
		t.Errorf("unknown: %v", err)
	}
	if err := secret.Get(ctx, env, &out, "tok", get.Options{Project: "p1", Name: "tok"}, false); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Errorf("both: %v", err)
	}
}

func TestListFiltersByName(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed(base, map[string]any{"name": "tok", "kind": "secret"})
	stub.Seed(base, map[string]any{"name": "tok2", "kind": "secret"})

	var out bytes.Buffer
	if err := secret.List(context.Background(), env, &out, list.Options{Project: "p1", Name: "tok"}); err != nil {
		t.Fatal(err)
	}
	// Core would match tok2 as well: names are matched exactly here
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 2 || !strings.Contains(lines[1], "id1") {
		t.Errorf("list:\n%s", out.String())
	}
}

func TestUpdate(t *testing.T) {
	stub, env := corestub.Env(t)
	stored := map[string]string{"tok": "old"}
	values(stub, stored)
	stub.Seed(base, map[string]any{"name": "tok", "kind": "secret"})
	ctx := context.Background()

	var out bytes.Buffer
	v := secret.Value{Literal: "new", LiteralSet: true}
	if err := secret.Update(ctx, env, nil, &out, "tok", "", update.Options{Project: "p1"}, v); err != nil {
		t.Fatal(err)
	}
	if stored["tok"] != "new" || !strings.Contains(out.String(), "value updated") || calls(stub, "PUT", base+"/id1") != 0 {
		t.Errorf("value only: %v %q", stored, out.String())
	}

	file := filepath.Join(t.TempDir(), "s.yaml")
	if err := os.WriteFile(file, []byte("name: tok\nkind: secret\nmetadata:\n  description: d\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := secret.Update(ctx, env, nil, &out, "id1", "", update.Options{Project: "p1", File: file}, secret.Value{}); err != nil {
		t.Fatal(err)
	}
	if calls(stub, "PUT", base+"/id1") != 1 || !strings.Contains(out.String(), "updated") {
		t.Errorf("file only: %q", out.String())
	}

	if err := secret.Update(ctx, env, nil, &out, "id1", "", update.Options{Project: "p1"}, secret.Value{}); err == nil || !strings.Contains(err.Error(), "nothing to update") {
		t.Errorf("nothing: %v", err)
	}
}

func TestDeleteByName(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed(base, map[string]any{"name": "tok", "kind": "secret"})

	var out bytes.Buffer
	if err := secret.Delete(context.Background(), env, nil, &out, "tok", del.Options{Project: "p1", Yes: true, Wait: true}); err != nil {
		t.Fatal(err)
	}
	if len(stub.Objects(base)) != 0 || out.String() != "Deleted secret id1.\n" {
		t.Errorf("left %v, output %q", stub.Objects(base), out.String())
	}
}

func TestCreateRefusesNameOutsidePathPattern(t *testing.T) {
	stub, env := corestub.Env(t)
	err := secret.Create(context.Background(), env, nil, &bytes.Buffer{}, create.Options{Project: "p1", Name: "my.token"}, secret.Value{})
	if err == nil || !strings.Contains(err.Error(), "invalid secret name") {
		t.Errorf("error %v", err)
	}
	if calls(stub, "POST", base) != 0 {
		t.Error("nothing must be created")
	}
}

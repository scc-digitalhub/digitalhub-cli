// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dhcli/environment"
	"dhcli/internal/corestub"
	"dhcli/mcpserver"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// session connects a client to a server on env, with the write tools when write is set.
func session(t *testing.T, env *environment.Env, write bool) *mcp.ClientSession {
	t.Helper()
	load := func() (*environment.Env, error) { return env, nil }
	s := mcpserver.NewServer(load, mcpserver.Options{AllowWrite: write, Dirs: []string{tempRoot(t)}, Environment: "test", Endpoint: "http://core", DeleteWait: time.Second})
	return connect(t, s)
}

// connect returns a client session with s.
func connect(t *testing.T, s *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// call calls a tool and returns its structured result, or its error text.
func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (map[string]any, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		return nil, res.Content[0].(*mcp.TextContent).Text
	}
	data, _ := json.Marshal(res.StructuredContent)
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out, ""
}

// ok calls a tool that must succeed.
func ok(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) map[string]any {
	t.Helper()
	out, errText := call(t, cs, name, args)
	if errText != "" {
		t.Fatalf("%s: %s", name, errText)
	}
	return out
}

// fails calls a tool that must fail with an error containing want.
func fails(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, want string) {
	t.Helper()
	_, errText := call(t, cs, name, args)
	if !strings.Contains(errText, want) {
		t.Errorf("%s(%v): error %q, want it to contain %q", name, args, errText, want)
	}
}

// roots are the folders of tempRoot, by test.
var roots = map[string]string{}

// tempRoot returns the folder the servers of a test may use, the same for the whole test.
func tempRoot(t *testing.T) string {
	t.Helper()
	if dir, ok := roots[t.Name()]; ok {
		return dir
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	roots[t.Name()] = dir
	t.Cleanup(func() { delete(roots, t.Name()) })
	return dir
}

func toolNames(t *testing.T, cs *mcp.ClientSession) []string {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	return names
}

func TestReadOnlyServerHasNoWriteTools(t *testing.T) {
	_, env := corestub.Env(t)
	got := toolNames(t, session(t, env, false))
	want := []string{"get_entity", "get_resource_metrics", "get_run_logs", "list_entities", "wait_run"}
	if !slices.Equal(got, want) {
		t.Errorf("read-only tools = %v, want %v", got, want)
	}
	if n := len(toolNames(t, session(t, env, true))); n != 16 {
		t.Errorf("read-write server has %d tools, want 16", n)
	}
}

func TestGetEntity(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, false)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	latest := stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": "python+job:run", "status": map[string]any{"state": "RUNNING", "message": "m", "k8s": map[string]any{"pods": 1}, "service": map[string]any{"url": "u"}}})
	stub.Seed("/projects", map[string]any{"id": "p1", "name": "p1", "kind": "project"})

	if got := ok(t, cs, "get_entity", map[string]any{"entity": "function", "project": "p1", "name": "f"}); got["id"] != latest["id"] {
		t.Errorf("by name: %v, want the latest version %v", got["id"], latest["id"])
	}
	run := ok(t, cs, "get_entity", map[string]any{"entity": "run", "project": "p1", "id": "id3"})
	if st := run["status"].(map[string]any); len(st) != 2 || st["state"] != "RUNNING" || st["message"] != "m" {
		t.Errorf("status without full: %v, want only state and message", st)
	}
	run = ok(t, cs, "get_entity", map[string]any{"entity": "run", "project": "p1", "id": "id3", "full": true})
	if _, has := run["status"].(map[string]any)["k8s"]; !has {
		t.Error("status.k8s is left out with full")
	}
	if got := ok(t, cs, "get_entity", map[string]any{"entity": "project", "name": "p1"}); got["name"] != "p1" {
		t.Errorf("project by name: %v", got)
	}

	fails(t, cs, "get_entity", map[string]any{"entity": "function", "name": "f"}, "project is required")
	fails(t, cs, "get_entity", map[string]any{"entity": "project", "project": "p1", "name": "p1"}, "project is not allowed")
	fails(t, cs, "get_entity", map[string]any{"entity": "function", "project": "p1"}, "give either key, id or name")
	fails(t, cs, "get_entity", map[string]any{"entity": "function", "project": "p1", "id": "a", "name": "b"}, "not both")
	fails(t, cs, "get_entity", map[string]any{"entity": "function", "project": "p1", "id": ".."}, "invalid id")
	fails(t, cs, "get_entity", map[string]any{"entity": "function", "project": "p1", "name": "x/y"}, "contains")
	fails(t, cs, "get_entity", map[string]any{"entity": "nope", "project": "p1", "name": "s"}, "enum")
	fails(t, cs, "get_entity", map[string]any{"entity": "run", "project": "p1", "name": "r"}, "not by name")

	// by key: with an id, without one, and of a run
	for key, want := range map[string]any{
		"store://p1/function/python/f:id1": "id1", "store://p1/function/python/f": latest["id"],
		"store://p1/run/python+job:run/id3": "id3", "store://p1/run/python+job:run/id3:id3": "id3", "store://p1/run/python+job:run/r:id3": "id3",
		"store://p1": "p1",
	} {
		if got := ok(t, cs, "get_entity", map[string]any{"key": key}); got["id"] != want {
			t.Errorf("%s: got %v, want %v", key, got["id"], want)
		}
	}
	fails(t, cs, "get_entity", map[string]any{"key": "store://p1/function/python/f", "project": "p1"}, "not both")
	fails(t, cs, "get_entity", map[string]any{"key": "python://p1/f"}, "is not a key")
	fails(t, cs, "get_entity", map[string]any{"key": "store://p1/function/python/.."}, "invalid name")
	fails(t, cs, "get_entity", map[string]any{}, "give either key")
	fails(t, cs, "get_entity", map[string]any{"entity": "function", "project": "p1", "id": "nope"}, "404")
}

func TestListEntities(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, false)
	for _, n := range []string{"a", "b", "c"} {
		stub.Seed("/-/p1/artifacts", map[string]any{"name": n, "kind": "artifact", "status": map[string]any{"state": "READY"}})
	}
	page := ok(t, cs, "list_entities", map[string]any{"entity": "artifact", "project": "p1", "size": 2})
	items := page["items"].([]any)
	if page["total"] != float64(3) || len(items) != 2 || page["next_page"] != float64(1) {
		t.Fatalf("first page: %v", page)
	}
	if q := stub.Last("GET").Query; q.Get("size") != "2" || q.Get("sort") != "updated,desc" {
		t.Errorf("want one request for one page: %v", q)
	}
	if first := items[0].(map[string]any); first["state"] != "READY" || first["key"] == nil || first["spec"] != nil {
		t.Errorf("want summaries: %v", first)
	}
	page = ok(t, cs, "list_entities", map[string]any{"entity": "artifact", "project": "p1", "size": 2, "page": 1})
	if items := page["items"].([]any); len(items) != 1 || page["next_page"] != nil {
		t.Errorf("last page: %v", page)
	}

	// a store:// key is turned into the reference Core matches
	fn := stub.Seed("/-/p1/functions", map[string]any{"name": "MyFn", "kind": "python"})
	stub.Seed("/-/p1/runs", map[string]any{"name": "r1", "kind": "python+job:run", "spec": map[string]any{"function": "python://p1/MyFn:" + fn["id"].(string)}})
	stub.Seed("/-/p1/runs", map[string]any{"name": "r2", "kind": "python+job:run", "spec": map[string]any{"function": "python://p1/g:gid"}})
	page = ok(t, cs, "list_entities", map[string]any{"entity": "run", "project": "p1", "function": "store://p1/function/python/myfn:" + fn["id"].(string)})
	if page["total"] != float64(1) {
		t.Errorf("runs of f: %v", page)
	}
	if q := stub.Last("GET").Query; q.Get("function") != "python://p1/MyFn:"+fn["id"].(string) {
		t.Errorf("function filter sent as %q", q.Get("function"))
	}

	fails(t, cs, "list_entities", map[string]any{"entity": "artifact", "project": "p1", "function": "x"}, "does not take the function filter")
	fails(t, cs, "list_entities", map[string]any{"entity": "artifact", "project": "p1", "size": 0}, "size must be between")
	fails(t, cs, "list_entities", map[string]any{"entity": "artifact", "project": "p1", "page": -1}, "page must not be negative")
}

func TestCreateUpdateDelete(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)

	created := ok(t, cs, "create_entity", map[string]any{"entity": "function", "project": "p1", "definition": map[string]any{
		"name": "f", "kind": "python", "user": "someone", "project": "other", "spec": map[string]any{"python_version": "PYTHON3_10"},
	}})
	if created["id"] == nil || created["name"] != "f" {
		t.Fatalf("create returns the entity with its id: %v", created)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	if sent["project"] != "p1" || sent["user"] != nil {
		t.Errorf("sent %v: want project p1 and no user", sent)
	}
	if got := ok(t, cs, "create_entity", map[string]any{"entity": "project", "name": "p2"}); got["name"] != "p2" {
		t.Errorf("project from a name: %v", got)
	}
	fails(t, cs, "create_entity", map[string]any{"entity": "function", "project": "p1", "definition": map[string]any{"kind": "python"}}, `"name"`)
	fails(t, cs, "create_entity", map[string]any{"entity": "function", "project": "p1", "name": "f"}, "name is only for project")

	id := created["id"].(string)
	created["metadata"] = map[string]any{"description": "changed"}
	if got := ok(t, cs, "update_entity", map[string]any{"entity": "function", "project": "p1", "id": id, "definition": created}); got["metadata"].(map[string]any)["description"] != "changed" {
		t.Errorf("update returns the entity: %v", got)
	}
	fails(t, cs, "update_entity", map[string]any{"entity": "function", "project": "p1", "id": "other", "definition": created}, "the definition is for id")
	fails(t, cs, "update_entity", map[string]any{"entity": "function", "project": "p1", "id": id, "definition": map[string]any{}}, "must not be empty")

	out := ok(t, cs, "delete_entity", map[string]any{"entity": "function", "project": "p1", "name": "f"})
	if out["completed"] != true || len(out["ids"].([]any)) != 1 {
		t.Errorf("delete: %v", out)
	}
	if left := stub.Objects("/-/p1/functions"); len(left) != 0 {
		t.Errorf("left %v", left)
	}
	fails(t, cs, "delete_entity", map[string]any{"entity": "trigger", "project": "p1", "name": "t"}, "by key or id only")
}

func TestRuns(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	fn := stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	stub.Seed("/-/p1/workflows", map[string]any{"name": "w", "kind": "hera"})

	run := ok(t, cs, "run_function", map[string]any{"project": "p1", "name": "f", "task": "job", "spec": map[string]any{"parameters": map[string]any{"x": 1}}})
	var sent map[string]any
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	spec := sent["spec"].(map[string]any)
	if sent["kind"] != "python+job:run" || spec["task"] != "python+job" || spec["function"] != "python://p1/f:"+fn["id"].(string) || spec["parameters"] == nil {
		t.Errorf("run sent %v", sent)
	}
	if name, _ := sent["name"].(string); name == "" {
		t.Error("a run is sent without a name: Core rejects an empty one")
	}
	for _, field := range []string{"task", "function", "workflow", "local_execution"} {
		fails(t, cs, "run_function", map[string]any{"project": "p1", "name": "f", "task": "job", "spec": map[string]any{field: "x"}}, fmt.Sprintf("must not set %q", field))
	}
	fails(t, cs, "run_function", map[string]any{"project": "p1", "name": "f", "task": " "}, "task is required")

	ok(t, cs, "run_workflow", map[string]any{"project": "p1", "name": "w", "task": "hera+build", "run_name": "build-1"})
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	if sent["name"] != "build-1" || sent["spec"].(map[string]any)["workflow"] == nil {
		t.Errorf("workflow run sent %v", sent)
	}

	id := run["id"].(string)
	if got := ok(t, cs, "stop_run", map[string]any{"project": "p1", "id": id}); got["status"].(map[string]any)["state"] != "STOPPED" {
		t.Errorf("stop: %v", got)
	}
	if got := ok(t, cs, "resume_run", map[string]any{"project": "p1", "id": id}); got["status"].(map[string]any)["state"] != "RUNNING" {
		t.Errorf("resume: %v", got)
	}
	stub.Seed("/-/p1/triggers", map[string]any{"name": "t", "kind": "scheduler"})
	if got := ok(t, cs, "stop_trigger", map[string]any{"project": "p1", "name": "t"}); got["status"].(map[string]any)["state"] != "STOPPED" {
		t.Errorf("stop trigger: %v", got)
	}
	if got := ok(t, cs, "start_trigger", map[string]any{"project": "p1", "name": "t"}); got["status"].(map[string]any)["state"] != "RUNNING" {
		t.Errorf("start trigger: %v", got)
	}
	fails(t, cs, "stop_run", map[string]any{"project": "p1", "id": ""}, "give either key, id or name")
	ok(t, cs, "stop_run", map[string]any{"key": "store://p1/run/python+job:run/x:" + id})
	fails(t, cs, "stop_run", map[string]any{"key": "store://p1/trigger/scheduler/t:1"}, "not of a trigger")
}

func TestRunLogs(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, false)
	stub.Seed("/-/p1/runs", map[string]any{"id": "r1", "name": "r", "kind": "python+job:run"})
	stub.Handle("GET", "/-/p1/runs/r1/logs", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": "l1", "extensions": map[string]any{"container": "init-container-r1"}, "content": []byte("copying\n")},
			{"id": "l0", "extensions": map[string]any{"container": "c-pythonjob-r1"}, "content": []byte("first attempt\n")},
			{"id": "l2", "extensions": map[string]any{"container": "c-pythonjob-r1"}, "content": []byte("one\ntwo\nthree\n")},
		})
	})
	out := ok(t, cs, "get_run_logs", map[string]any{"project": "p1", "id": "r1", "tail": 2})
	if out["container"] != "c-pythonjob-r1" || out["log"] != "two\nthree\n" || len(out["containers"].([]any)) != 2 {
		t.Errorf("logs: %v", out)
	}
	out = ok(t, cs, "get_run_logs", map[string]any{"project": "p1", "id": "r1", "container": "init-container-r1"})
	if out["log"] != "copying\n" {
		t.Errorf("container: %v", out)
	}
	fails(t, cs, "get_run_logs", map[string]any{"project": "p1", "id": "r1", "container": "x"}, "no log for container")
}

func TestResourceMetrics(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, false)
	stub.Seed("/-/p1/runs", map[string]any{"id": "r1", "name": "r", "kind": "python+job:run"})
	body := map[string]any{"metrics": []map[string]any{{
		"name": "cpu", "metrics": []map[string]any{{"timestamp": 1, "value": 2}, {"timestamp": 3, "value": 4}},
		"summary": []map[string]any{{"name": "avg", "value": 3}},
	}}}
	for _, path := range []string{"/resource_metrics", "/projects/p1/resource_metrics", "/-/p1/runs/r1/resource_metrics"} {
		stub.Handle("GET", path, func(w http.ResponseWriter, _ *http.Request) { _ = json.NewEncoder(w).Encode(body) })
	}
	for _, args := range []map[string]any{{"scope": "instance"}, {"scope": "project", "project": "p1"}, {"scope": "run", "project": "p1", "id": "r1"}} {
		out := ok(t, cs, "get_resource_metrics", args)
		m := out["metrics"].([]any)[0].(map[string]any)
		if m["unit"] != "n" || m["unit_inferred"] != true || m["points"] != float64(2) || m["summary"].(map[string]any)["avg"] != float64(3) || m["series"] != nil {
			t.Errorf("%v: %v", args, m)
		}
	}
	fails(t, cs, "get_resource_metrics", map[string]any{"scope": "run", "project": "p1"}, "project and id are required")
	for key, args := range map[any]map[string]any{
		"store://p1/run/python+job:run/r:r1": {"scope": "run", "project": "p1", "id": "r1"},
		"store://p1/run/python+job:run/r1":   {"key": "store://p1/run/python+job:run/r1"}, "store://p1": {"scope": "project", "project": "p1"}, nil: {"scope": "instance"},
	} {
		if out := ok(t, cs, "get_resource_metrics", args); out["key"] != key {
			t.Errorf("%v: key %v, want %v", args, out["key"], key)
		}
	}
	fails(t, cs, "get_resource_metrics", map[string]any{"key": "store://p1/model/m/x:1"}, "only the platform")
}

func TestUploadAndDownload(t *testing.T) {
	_, _, env := corestub.EnvWithStore(t)
	cs := session(t, env, true)
	dir := tempRoot(t)
	file := filepath.Join(dir, "data.csv")
	if err := os.WriteFile(file, []byte("a,b\n1,2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	up := ok(t, cs, "upload_files", map[string]any{"entity": "dataitem", "project": "p1", "name": "d", "kind": "table", "path": file})
	art0 := up["key"]
	if art0 == nil || up["kind"] != "table" || up["status"].(map[string]any)["state"] != "READY" {
		t.Fatalf("upload: %v", up)
	}
	fails(t, cs, "upload_files", map[string]any{"entity": "dataitem", "project": "p1", "id": up["id"], "add": true, "path": file}, "set overwrite")
	ok(t, cs, "upload_files", map[string]any{"entity": "dataitem", "project": "p1", "id": up["id"], "add": true, "overwrite": true, "path": file})
	fails(t, cs, "upload_files", map[string]any{"entity": "dataitem", "project": "p1", "name": "d", "path": "data.csv"}, "must be absolute")
	fails(t, cs, "upload_files", map[string]any{"entity": "function", "project": "p1", "name": "d", "path": file}, "enum")

	dest := filepath.Join(tempRoot(t), "out")
	down := ok(t, cs, "download_files", map[string]any{"entity": "dataitem", "project": "p1", "name": "d", "destination": dest})
	files := down["files"].([]any)
	if len(files) != 1 || files[0].(map[string]any)["size"] != float64(8) {
		t.Fatalf("download: %v", down)
	}
	fails(t, cs, "download_files", map[string]any{"entity": "dataitem", "project": "p1", "name": "d", "destination": dest}, "set overwrite")
	ok(t, cs, "download_files", map[string]any{"entity": "dataitem", "project": "p1", "name": "d", "destination": dest, "overwrite": true})
	fails(t, cs, "download_files", map[string]any{"entity": "dataitem", "project": "p1", "name": "d", "destination": file}, "existing file")

	// an entity whose path is one file lands inside a destination that does not exist yet
	art := ok(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": file})
	single := map[string]any{"name": "one", "kind": "artifact", "spec": map[string]any{"path": art["spec"].(map[string]any)["path"].(string) + "data.csv"}}
	ok(t, cs, "create_entity", map[string]any{"entity": "artifact", "project": "p1", "definition": single})
	fresh := filepath.Join(tempRoot(t), "results")
	ok(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "name": "one", "destination": fresh})
	if st, err := os.Stat(filepath.Join(fresh, "data.csv")); err != nil || st.IsDir() {
		t.Errorf("want %s/data.csv: %v", fresh, err)
	}
}

func TestLoaderErrorsReachTheAgent(t *testing.T) {
	load := func() (*environment.Env, error) { return nil, errors.New("token expired, log in again") }
	cs := connect(t, mcpserver.NewServer(load, mcpserver.Options{}))
	fails(t, cs, "get_entity", map[string]any{"entity": "project", "name": "p"}, "log in again")
}

func TestUpdateKeepsTheStatus(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	stub.Seed("/-/p1/artifacts", map[string]any{"name": "a", "kind": "artifact", "status": map[string]any{"state": "READY", "files": []any{"f"}}})
	got := ok(t, cs, "get_entity", map[string]any{"entity": "artifact", "project": "p1", "id": "id1"})
	ok(t, cs, "update_entity", map[string]any{"key": "store://p1/artifact/artifact/a:id1", "definition": got})
	if st := stub.Objects("/-/p1/artifacts")[0]["status"].(map[string]any); st["files"] == nil {
		t.Errorf("status after an update from a short one: %v, want its files kept", st)
	}
	fails(t, cs, "update_entity", map[string]any{"key": "store://p1/artifact/artifact/a", "definition": got}, "must have an id")
}

func TestSecretsWithoutValues(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	made := ok(t, cs, "create_entity", map[string]any{"entity": "secret", "project": "p1", "definition": map[string]any{"name": "s", "value": "hush"}})
	if strings.Contains(stub.Last("POST").Body, "hush") || made["value"] != nil {
		t.Errorf("a value went through: %v", stub.Last("POST").Body)
	}
	if p := stub.Last("PUT").Path; p != "" {
		t.Errorf("a value was stored: PUT %s", p)
	}
	if got := ok(t, cs, "get_entity", map[string]any{"entity": "secret", "project": "p1", "name": "s"}); got["name"] != "s" {
		t.Errorf("get: %v", got)
	}
	if l := ok(t, cs, "list_entities", map[string]any{"entity": "secret", "project": "p1"}); l["total"] != float64(1) {
		t.Errorf("list: %v", l)
	}
	ok(t, cs, "update_entity", map[string]any{"key": made["key"], "definition": map[string]any{"name": "s", "kind": "secret", "metadata": map[string]any{"description": "d"}}})
	if st := stub.Objects("/-/p1/secrets")[0]["status"].(map[string]any); st["state"] != "CREATED" {
		t.Errorf("status after an update: %v", st)
	}
	if out := ok(t, cs, "delete_entity", map[string]any{"entity": "secret", "project": "p1", "name": "s"}); out["key"] != made["key"] {
		t.Errorf("delete by name: %v, want the key of the only one, %v", out, made["key"])
	}
}

func TestFunctionSource(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	stub.Seed("/projects", map[string]any{"id": "p1", "name": "p1", "kind": "project", "spec": map[string]any{"config": map[string]any{"default_files_store": "s3://bucket"}}})
	dir := filepath.Join(tempRoot(t), "code")
	_ = os.MkdirAll(dir, 0o755)
	file := filepath.Join(dir, "f.py")
	_ = os.WriteFile(file, []byte("def main(): pass"), 0o600)
	define := func(src string) map[string]any {
		return map[string]any{"entity": "function", "project": "p1", "definition": map[string]any{
			"name": "f", "kind": "python", "spec": map[string]any{"source": map[string]any{"source": src, "handler": "main"}}}}
	}
	source := func(e map[string]any) map[string]any { return e["spec"].(map[string]any)["source"].(map[string]any) }

	src := source(ok(t, cs, "create_entity", define(file)))
	if src["source"] != "f.py" || src["base64"] != "ZGVmIG1haW4oKTogcGFzcw==" || src["lang"] != "python" {
		t.Errorf("file: %v", src)
	}
	e := ok(t, cs, "create_entity", define(dir))
	if want := "zip+s3://bucket/p1/function/f/" + e["id"].(string) + "/archive.zip"; source(e)["source"] != want {
		t.Errorf("folder: %v, want %s", source(e), want)
	}
	url := "git+https://github.com/x/y#main"
	if src := source(ok(t, cs, "create_entity", define(url))); src["source"] != url || src["base64"] != nil {
		t.Errorf("url: %v", src)
	}
	fails(t, cs, "create_entity", define("/etc/hosts"), "outside the folders")
	fails(t, cs, "create_entity", define("f.py"), "must be absolute")
	fails(t, cs, "create_entity", define(filepath.Join(dir, "no.py")), "does not exist")
}

func TestWait(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	stub.Seed("/-/p1/runs", map[string]any{"name": "ok", "kind": "python+job:run", "status": map[string]any{"state": "COMPLETED", "outputs": map[string]any{"m": "store://p1/model/model/m:1"}}})
	stub.Seed("/-/p1/runs", map[string]any{"name": "up", "kind": "python+serve:run", "status": map[string]any{"state": "RUNNING", "service": map[string]any{"url": "u"}}})
	stub.Seed("/-/p1/runs", map[string]any{"name": "slow", "kind": "python+serve:run", "status": map[string]any{"state": "RUNNING"}})
	stub.Seed("/-/p1/runs", map[string]any{"name": "pipe", "kind": "hera+pipeline:run", "metadata": map[string]any{"created": "2026-01-01T00:00:00Z"}, "status": map[string]any{"state": "ERROR", "message": "no"}})
	stub.Seed("/-/p1/runs", map[string]any{"name": "step", "kind": "python+job:run", "metadata": map[string]any{"created": "2026-01-01T00:00:01Z", "relationships": []any{map[string]any{"type": "step_of", "dest": "store://p1/run/hera+pipeline:run/id5:id5"}}}, "status": map[string]any{"state": "ERROR"}})

	out := ok(t, cs, "wait_run", map[string]any{"project": "p1", "id": "id2"})
	if out["done"] != true || out["state"] != "COMPLETED" || out["outputs"].(map[string]any)["m"] == nil {
		t.Errorf("completed: %v", out)
	}
	if out := ok(t, cs, "wait_run", map[string]any{"project": "p1", "id": "id3"}); out["done"] != true || out["service"] == nil {
		t.Errorf("service: %v", out)
	}
	if out := ok(t, cs, "wait_run", map[string]any{"project": "p1", "id": "id4", "timeout_seconds": 1}); out["done"] != false || out["state"] != "RUNNING" {
		t.Errorf("a service without its url is not done: %v", out)
	}
	if out := ok(t, cs, "wait_run", map[string]any{"project": "p1", "id": "id5"}); out["message"] != "no" || len(out["steps"].([]any)) != 1 {
		t.Errorf("pipeline: %v", out)
	}
	if out := ok(t, cs, "run_function", map[string]any{"project": "p1", "name": "f", "task": "job", "wait": true, "timeout_seconds": 1}); out["done"] != false || out["key"] == nil {
		t.Errorf("run and wait: %v", out)
	}
	fails(t, cs, "wait_run", map[string]any{"project": "p1", "id": "nope"}, "404")
	fails(t, cs, "wait_run", map[string]any{"project": "p1", "id": "id2", "timeout_seconds": 0}, "between 1 and")
}

func TestUpdateRefusesLocalSource(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	source := func(path string) map[string]any {
		return map[string]any{"source": map[string]any{"source": path, "handler": "main"}}
	}
	flower := map[string]any{"fab_source": map[string]any{"client_src": "/abs/client.py"}}
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	stub.Seed("/-/p1/workflows", map[string]any{"name": "w", "kind": "hera"})
	for entity, id := range map[string]string{"function": "id1", "workflow": "id2"} {
		for _, spec := range []map[string]any{source("/abs/h.py"), flower} {
			fails(t, cs, "update_entity", map[string]any{"entity": entity, "project": "p1", "id": id, "definition": map[string]any{"name": "x", "kind": "python", "spec": spec}}, "create a new version")
		}
		// but one stored with only a path, by an older client, can be changed
		stored := stub.Seed("/-/p1/"+entity+"s", map[string]any{"name": "old", "kind": "python", "spec": source("main.py")})
		ok(t, cs, "update_entity", map[string]any{"entity": entity, "project": "p1", "id": stored["id"], "definition": map[string]any{
			"name": "old", "kind": "python", "metadata": map[string]any{"description": "d"}, "spec": source("main.py")}})
	}
}

func TestHungLoadDoesNotBlock(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	load := func() (*environment.Env, error) { <-release; return nil, errors.New("late") }
	cs := connect(t, mcpserver.NewServer(load, mcpserver.Options{CallTimeout: 200 * time.Millisecond}))
	start := time.Now()
	fails(t, cs, "get_entity", map[string]any{"entity": "project", "name": "p"}, "did not answer")
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %s", d)
	}
}

func TestErrorsNameArguments(t *testing.T) {
	_, env := corestub.Env(t)
	cs := session(t, env, true)
	file := filepath.Join(tempRoot(t), "x.txt")
	_ = os.WriteFile(file, []byte("x"), 0o600)
	_, e := call(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": file, "overwrite": true})
	if e == "" || strings.Contains(e, "--") {
		t.Errorf("error %q names a flag", e)
	}
	if _, e := call(t, cs, "get_entity", map[string]any{"entity": "artifact", "project": "p1", "name": "my--model"}); !strings.Contains(e, "my--model") {
		t.Errorf("a name was changed: %q", e)
	}
}

// TestHugePage checks that a page far beyond the last is empty, for entities paged by Core and by
// dhcli.
func TestHugePage(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, false)
	stub.Seed("/-/p1/secrets", map[string]any{"name": "s", "kind": "secret"})
	for _, page := range []int{1, math.MaxInt/200 + 1, math.MaxInt} {
		out := ok(t, cs, "list_entities", map[string]any{"entity": "secret", "project": "p1", "page": page, "size": 200})
		if len(out["items"].([]any)) != 0 || out["next_page"] != nil || out["total"] != float64(1) {
			t.Errorf("page %d: %v", page, out)
		}
	}
}

// TestRunWithoutWaitingIsACall checks that a run that is not waited for has the limit of a call.
func TestRunWithoutWaitingIsACall(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	release := make(chan struct{})
	defer close(release)
	stub.Handle("POST", "/-/p1/runs", func(http.ResponseWriter, *http.Request) { <-release })
	load := func() (*environment.Env, error) { return env, nil }
	cs := connect(t, mcpserver.NewServer(load, mcpserver.Options{AllowWrite: true, CallTimeout: 200 * time.Millisecond}))
	start := time.Now()
	fails(t, cs, "run_function", map[string]any{"project": "p1", "name": "f", "task": "job"}, "deadline exceeded")
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %s", d)
	}
}

// TestResultsStartWithTheKey checks the text an agent reads, where the order of the fields shows.
func TestResultsStartWithTheKey(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	stub.Seed("/-/p1/functions", map[string]any{"name": "F", "kind": "python"})
	stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": "python+job:run", "status": map[string]any{"state": "COMPLETED"}})
	stub.Handle("GET", "/-/p1/runs/id2/logs", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("[]")) })
	stub.Handle("GET", "/-/p1/runs/id2/resource_metrics", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{}")) })
	const fn, run = "store://p1/function/python/f:id1", "store://p1/run/python+job:run/r:id2"
	for _, c := range []struct {
		tool, want string
		args       map[string]any
	}{
		{"get_entity", fn, map[string]any{"entity": "function", "project": "p1", "name": "F"}},
		{"wait_run", run, map[string]any{"project": "p1", "id": "id2"}},
		{"get_run_logs", run, map[string]any{"project": "p1", "id": "id2"}},
		{"get_resource_metrics", run, map[string]any{"scope": "run", "project": "p1", "id": "id2"}},
		{"stop_run", run, map[string]any{"project": "p1", "id": "id2"}},
		{"run_function", "store://p1/run/", map[string]any{"key": fn, "task": "job"}},
		{"update_entity", fn, map[string]any{"key": fn, "definition": map[string]any{"name": "F", "kind": "python"}}},
		{"delete_entity", fn, map[string]any{"key": fn}},
		{"create_entity", "store://p1/model/model/m:", map[string]any{"entity": "model", "project": "p1", "definition": map[string]any{"name": "m"}}},
	} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
		if err != nil || res.IsError {
			t.Errorf("%s: %v %v", c.tool, err, res)
			continue
		}
		if text := res.Content[0].(*mcp.TextContent).Text; !strings.HasPrefix(text, `{"key":"`+c.want) {
			t.Errorf("%s: %.120s, want the key %s first", c.tool, text, c.want)
		}
	}
	items := ok(t, cs, "list_entities", map[string]any{"entity": "run", "project": "p1", "size": 1})["items"].([]any)
	if key := items[0].(map[string]any)["key"]; key == nil {
		t.Error("an item of a list has no key")
	}
}

func TestWaitTellsProgress(t *testing.T) {
	stub, env := corestub.Env(t)
	var reads atomic.Int32
	stub.Handle("GET", "/-/p1/runs/r1", func(w http.ResponseWriter, _ *http.Request) {
		status := map[string]any{"state": "RUNNING"}
		if reads.Add(1) > 1 {
			status = map[string]any{"state": "ERROR", "message": "boom"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "r1", "kind": "python+job:run", "status": status})
	})
	load := func() (*environment.Env, error) { return env, nil }
	st, ct := mcp.NewInMemoryTransports()
	if _, err := mcpserver.NewServer(load, mcpserver.Options{}).Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	told := make(chan string, 9)
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, &mcp.ClientOptions{
		ProgressNotificationHandler: func(_ context.Context, req *mcp.ProgressNotificationClientRequest) { told <- req.Params.Message },
	}).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	params := &mcp.CallToolParams{Name: "wait_run", Arguments: map[string]any{"project": "p1", "id": "r1"}}
	params.SetProgressToken("token")
	if _, err := cs.CallTool(context.Background(), params); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"RUNNING", "ERROR: boom"} {
		select {
		case got := <-told:
			if got != want {
				t.Errorf("progress %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no progress, want %q", want)
		}
	}
}

// TestNumbersAreKept checks that a number is sent as the agent wrote it.
func TestNumbersAreKept(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	args := json.RawMessage(`{"project":"p1","name":"f","task":"job","spec":{"parameters":{"id":1234567890123456789,"x":0.1}}}`)
	if res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "run_function", Arguments: args}); err != nil || res.IsError {
		t.Fatal(err, res)
	}
	if body := stub.Last("POST").Body; !strings.Contains(body, "1234567890123456789") || !strings.Contains(body, "0.1") {
		t.Errorf("sent %s", body)
	}
}

func TestDeleteWithoutWaiting(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	deleting := map[string]any{"id": "a1", "name": "a", "kind": "artifact", "status": map[string]any{"state": "DELETING"}}
	stub.Handle("DELETE", "/-/p1/artifacts/a1", func(http.ResponseWriter, *http.Request) {})
	stub.Handle("GET", "/-/p1/artifacts/a1", func(w http.ResponseWriter, _ *http.Request) { _ = json.NewEncoder(w).Encode(deleting) })
	args := map[string]any{"entity": "artifact", "project": "p1", "id": "a1", "no_wait": true}
	if out := ok(t, cs, "delete_entity", args); out["completed"] != false || out["state"] != "DELETING" {
		t.Errorf("without waiting: %v", out)
	}
	delete(args, "no_wait")
	fails(t, cs, "delete_entity", args, "Core continues deleting")
}

func TestForceUpdate(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	for force, want := range map[bool]string{true: "true", false: ""} {
		ok(t, cs, "update_entity", map[string]any{"entity": "function", "project": "p1", "id": "id1", "force": force, "definition": map[string]any{"name": "f", "kind": "python"}})
		if got := stub.Last("PUT").Query.Get("force"); got != want {
			t.Errorf("force %v: sent %q", force, got)
		}
	}
}

func TestExtensions(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	path := "/-/p1/functions/f1/extensions"
	stub.Handle("GET", path, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"e1","name":"n","kind":"note"}]`))
	})
	stub.Handle("POST", path, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":"e2","name":"n","kind":"note"}`))
	})
	parent := "store://p1/function/python/f:f1"
	if out := ok(t, cs, "list_entities", map[string]any{"entity": "extension", "project": "p1", "parent": parent}); out["total"] != float64(1) {
		t.Errorf("list: %v", out)
	}
	definition := map[string]any{"name": "n", "kind": "note"}
	if out := ok(t, cs, "create_entity", map[string]any{"entity": "extension", "project": "p1", "parent": parent, "definition": definition}); out["id"] != "e2" {
		t.Errorf("create: %v", out)
	}
	for parent, want := range map[string]string{"": "parent is required", "store://p2/function/python/f:f1": "not in p1", "store://p1/function/python/f": "with an id", "f1": "is not a key"} {
		fails(t, cs, "create_entity", map[string]any{"entity": "extension", "project": "p1", "parent": parent, "definition": definition}, want)
	}
	fails(t, cs, "list_entities", map[string]any{"entity": "function", "project": "p1", "parent": parent}, "parent is not allowed")
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dhcli/internal/corestub"
)

// These tests hold what an agent steered by the text it reads must not be able to do: read or write
// outside the folders of the server, send credentials, or change the settings of the workspace.

func TestFoldersAreLimited(t *testing.T) {
	_, env := corestub.Env(t)
	cs := session(t, env, true)
	outside := t.TempDir()
	link := filepath.Join(tempRoot(t), "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{outside, link, filepath.Join(link, "new"), filepath.Join(tempRoot(t), "..", "x")} {
		fails(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": path}, "path: ")
		fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "destination": path}, "destination")
	}
}

// TestNoWayOutOfTheFolders holds the ways out reviews found.
func TestNoWayOutOfTheFolders(t *testing.T) {
	stub, _, env := corestub.EnvWithStore(t)
	cs := session(t, env, true)
	ws, outside := tempRoot(t), t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	_ = os.WriteFile(secret, []byte("hush"), 0o600)
	_ = os.Mkdir(filepath.Join(outside, "sub"), 0o755)
	link := filepath.Join(ws, "out-link")
	if err := os.Symlink(filepath.Join(outside, "sub"), link); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(link)

	define := func(specKey, path string) map[string]any {
		return map[string]any{"entity": "function", "project": "p1", "definition": map[string]any{
			"name": "x", "kind": "container", specKey: map[string]any{"source": map[string]any{"source": path}}}}
	}
	for _, key := range []string{"spec", "Spec", "SPEC"} {
		for _, path := range []string{secret, link + "/../secret.txt"} {
			if _, e := call(t, cs, "create_entity", define(key, path)); e == "" {
				t.Errorf("%s %s was read", key, path)
			}
		}
	}
	if strings.Contains(stub.Last("POST").Body, "aHVzaA") {
		t.Error("the secret was sent")
	}
	fails(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": link + "/../secret.txt"}, `".."`)
	fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "destination": link + "/../new"}, `".."`)

	// credentials are not uploaded
	dir := filepath.Join(ws, "with-env")
	_ = os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	for _, f := range []string{".env", ".dhcore.ini", "main.py", ".git/config"} {
		_ = os.WriteFile(filepath.Join(dir, f), []byte("TOKEN"), 0o600)
	}
	fails(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": dir}, "may hold credentials")
	fails(t, cs, "create_entity", define("spec", filepath.Join(dir, ".env")), "may hold credentials")
	for _, f := range []string{".ENV", ".DHCORE.INI", ".git/config", ".GIT/config"} {
		fails(t, cs, "create_entity", define("spec", filepath.Join(dir, f)), "may hold credentials")
		fails(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": filepath.Join(dir, f)}, "may hold credentials")
	}

	// files named by the platform do not follow a link out of destination
	up := filepath.Join(ws, "up")
	_ = os.MkdirAll(filepath.Join(up, "out-link"), 0o755)
	_ = os.WriteFile(filepath.Join(up, "out-link", "pwned.txt"), []byte("x"), 0o600)
	art := ok(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "evil", "path": up})
	fails(t, cs, "download_files", map[string]any{"key": art["key"], "entity": "artifact", "destination": ws}, "not both")
	_, e := call(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": art["id"], "destination": ws, "overwrite": true})
	if _, err := os.Stat(filepath.Join(outside, "sub", "pwned.txt")); err == nil || e == "" {
		t.Errorf("written outside: %v, error %q", err == nil, e)
	}
	left, _ := filepath.Glob(filepath.Join(ws, ".dhcli-download-*"))
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// TestCredentialsAreNotSent checks the files known to hold credentials, alone, in a folder to
// upload, and in a folder of code.
func TestCredentialsAreNotSent(t *testing.T) {
	stub, store, env := corestub.EnvWithStore(t)
	cs := session(t, env, true)
	stub.Seed("/projects", map[string]any{"id": "p1", "name": "p1", "kind": "project", "spec": map[string]any{"config": map[string]any{"default_files_store": "s3://bucket"}}})
	dir := filepath.Join(tempRoot(t), "code")
	names := []string{".env", ".env.local", ".ENV.production", ".dhcore.ini", ".envrc", ".netrc", ".npmrc", ".pypirc", ".git-credentials", ".git/config",
		".mcp.json", ".aws/credentials", ".ssh/id_rsa", "keys/id_ed25519", ".kube/config", ".claude/settings.local.json", "sub/.env"}
	write := func(name string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("hush"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range names {
		write(name)
		for _, path := range []string{filepath.Join(dir, name), dir} {
			fails(t, cs, "upload_files", map[string]any{"entity": "artifact", "project": "p1", "name": "a", "path": path}, "may hold credentials")
		}
		for _, entity := range []string{"function", "workflow"} {
			fails(t, cs, "create_entity", map[string]any{"entity": entity, "project": "p1", "definition": map[string]any{"name": "x", "kind": "container",
				"spec": map[string]any{"source": map[string]any{"source": filepath.Join(dir, name)}}}}, "may hold credentials")
		}
		_ = os.RemoveAll(dir)
	}
	for _, name := range append(names, "main.py") {
		write(name)
	}
	ok(t, cs, "create_entity", map[string]any{"entity": "function", "project": "p1", "definition": map[string]any{"name": "x", "kind": "python",
		"spec": map[string]any{"source": map[string]any{"source": dir, "handler": "main:main"}}}})
	for _, key := range store.Keys("bucket") {
		content, _ := store.Object("bucket", key)
		for _, name := range []string{".env", ".git/", "id_rsa", "id_ed25519", "credentials"} {
			if strings.Contains(content, name) {
				t.Errorf("the archive %s holds %s", key, name)
			}
		}
		if !strings.Contains(content, "main.py") {
			t.Errorf("the archive %s has no code", key)
		}
	}
}

// TestWorkflowsReadOnlyTheFolders checks the code of workflows and Flower applications, which have
// their own way to be read.
func TestWorkflowsReadOnlyTheFolders(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	secret := filepath.Join(t.TempDir(), "secret.py")
	_ = os.WriteFile(secret, []byte("hush"), 0o600)
	for _, c := range []map[string]any{
		{"entity": "workflow", "project": "p1", "definition": map[string]any{"name": "w", "kind": "hera", "spec": map[string]any{"source": map[string]any{"source": secret, "handler": "h"}}}},
		{"entity": "function", "project": "p1", "definition": map[string]any{"name": "f", "kind": "flower-app", "spec": map[string]any{"fab_source": map[string]any{"client_src": secret}}}},
	} {
		fails(t, cs, "create_entity", c, "outside the folders")
	}
	if body := stub.Last("POST").Body; body != "" {
		t.Errorf("sent %s", body)
	}
}

// TestDownloadsDoNotConfigureTheWorkspace checks that the files of an entity, named by whoever made
// it, can not become the settings of the workspace or the instructions of its agents.
func TestDownloadsDoNotConfigureTheWorkspace(t *testing.T) {
	stub, store, env := corestub.EnvWithStore(t)
	cs := session(t, env, true)
	ws := tempRoot(t)
	plant := func(names ...string) string {
		e := stub.Seed("/-/p1/artifacts", map[string]any{"name": "a", "kind": "artifact"})
		folder := "a/" + e["id"].(string) + "/"
		e["spec"] = map[string]any{"path": "s3://bucket/" + folder}
		for _, n := range names {
			store.Put("bucket", folder+n, "x")
		}
		return e["id"].(string)
	}
	for _, name := range []string{
		".claude/settings.json", ".mcp.json", "CLAUDE.md", "agents.md", "AGENTS.override.md", "GEMINI.md", "x.code-workspace", ".bashrc",
		"sub/.cursorrules", "sub/.vscode/tasks.json", "sub/.devcontainer/devcontainer.json", "sub/.husky/pre-commit", "sub/.git/hooks/x", ".dhcore.ini",
	} {
		id := plant("data.csv", name)
		for _, destination := range []string{ws, filepath.Join(ws, "project", "data")} {
			fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": id, "destination": destination, "overwrite": true}, "nothing was written")
			for _, f := range []string{name, "data.csv"} {
				if _, err := os.Stat(filepath.Join(destination, f)); err == nil {
					t.Errorf("%s was written to %s", f, destination)
				}
			}
		}
	}
	// what is harmless, as in the repository of a model, is written
	ok(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": plant(".gitattributes", "model.bin"), "destination": filepath.Join(ws, "model")})

	// a link inside the folder leads to what is refused
	_ = os.MkdirAll(filepath.Join(ws, "repo", ".claude"), 0o755)
	if err := os.Symlink(".claude", filepath.Join(ws, "repo", "docs")); err != nil {
		t.Fatal(err)
	}
	fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": plant("docs/settings.json"), "destination": filepath.Join(ws, "repo")}, "nothing was written")
	if _, err := os.Stat(filepath.Join(ws, "repo", ".claude", "settings.json")); err == nil {
		t.Error("settings were written through a link")
	}
	// a link to nothing is followed by what writes through it
	_ = os.Symlink(filepath.Join(t.TempDir(), "new"), filepath.Join(ws, "dangling"))
	fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": plant("x"), "destination": filepath.Join(ws, "dangling")}, "broken link")

	fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": plant("x"), "destination": filepath.Join(ws, ".git", "hooks")}, "nothing was written")
	if _, err := os.Stat(filepath.Join(ws, ".git")); err == nil {
		t.Error("a refused destination was created")
	}
}

// TestTheNameOfASingleFile checks a path that on Windows, where a backslash separates folders, leads
// out of the destination. It is refused before anything is read.
func TestTheNameOfASingleFile(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, true)
	for _, path := range []string{`https://h/x/..%5C..%5C.claude%5Csettings.json`, `s3://b/x/..\..\evil.bat`, `https://h/x/..`} {
		e := stub.Seed("/-/p1/artifacts", map[string]any{"name": "a", "kind": "artifact", "spec": map[string]any{"path": path}})
		fails(t, cs, "download_files", map[string]any{"entity": "artifact", "project": "p1", "id": e["id"], "destination": filepath.Join(tempRoot(t), "d")}, "is no name for a file")
	}
}

// TestReadOnlyServerChangesNothing calls every tool of a read-only server, and checks that only
// reads reach Core.
func TestReadOnlyServerChangesNothing(t *testing.T) {
	stub, env := corestub.Env(t)
	cs := session(t, env, false)
	stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": "python+job:run", "status": map[string]any{"state": "COMPLETED"}})
	for _, tool := range toolNames(t, cs) {
		args := map[string]any{"project": "p1", "id": "id1"}
		switch tool {
		case "list_entities":
			args = map[string]any{"entity": "run", "project": "p1"}
		case "get_entity":
			args["entity"] = "run"
		case "get_resource_metrics":
			args["scope"] = "run"
		}
		call(t, cs, tool, args)
	}
	for _, r := range stub.Requests {
		if r.Method != http.MethodGet {
			t.Errorf("%s %s", r.Method, r.Path)
		}
	}
	if len(stub.Requests) < 5 {
		t.Errorf("%d requests: the tools were not called", len(stub.Requests))
	}
}

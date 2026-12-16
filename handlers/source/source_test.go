// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package source

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLocal(t *testing.T) {
	for in, want := range map[string]string{
		"main.py": "main.py", "/abs/main.py": "/abs/main.py", "file:///abs/main.py": "/abs/main.py", "FILE:///abs/main.py": "/abs/main.py",
		"git+https://x/y": "", "s3://b/k": "", "": "",
	} {
		got, local := Local(map[string]any{"source": map[string]any{"source": in}})
		if local != (want != "") || local && got != want {
			t.Errorf("%q: %q, %v; want %q", in, got, local, want)
		}
	}
	if _, local := Local(map[string]any{"source": map[string]any{"source": "main.py", "base64": "eA=="}}); local {
		t.Error("code already in base64 is read again")
	}
	if _, local := Local(nil); local {
		t.Error("no spec has a local source")
	}
}

func TestPrepare(t *testing.T) {
	t.Chdir(t.TempDir())
	_ = os.Mkdir("sub", 0o755)
	for _, f := range []string{"main.py", "sub/main.py", "model.sql", "Dockerfile"} {
		_ = os.WriteFile(f, []byte("x"), 0o600)
	}
	abs, _ := filepath.Abs("main.py")
	for _, c := range []struct {
		name, kind string
		source     map[string]any
		want       map[string]any
		err        string
	}{
		{"file", "python", map[string]any{"source": "main.py", "handler": "main"}, map[string]any{"source": "main.py", "base64": "eA==", "lang": "python"}, ""},
		{"file below", "python", map[string]any{"source": "./sub/main.py", "handler": "main"}, map[string]any{"source": "sub/main.py"}, ""},
		{"absolute path, which Core can not run", "python", map[string]any{"source": abs, "handler": "main"}, map[string]any{"source": "main.py", "base64": "eA=="}, ""},
		{"dbt", "dbt", map[string]any{"source": "model.sql"}, map[string]any{"lang": "sql", "base64": "eA=="}, ""},
		{"dbt in python", "dbt", map[string]any{"source": "main.py"}, map[string]any{"lang": "python"}, ""},
		{"container", "container", map[string]any{"source": "Dockerfile"}, map[string]any{"base64": "eA==", "lang": nil}, ""},
		{"ray needs no handler", "ray", map[string]any{"source": "main.py"}, map[string]any{"lang": "python"}, ""},
		{"URL", "python", map[string]any{"source": "git+https://x/y", "handler": "main"}, map[string]any{"source": "git+https://x/y", "lang": "python", "base64": nil}, ""},
		{"URL without handler", "python", map[string]any{"source": "git+https://x/y"}, nil, "handler is required"},
		{"no handler", "hera", map[string]any{"source": "main.py"}, nil, "handler is required"},
		{"wrong file", "python", map[string]any{"source": "model.sql", "handler": "main"}, nil, "use a .py file"},
		{"missing", "python", map[string]any{"source": "no.py", "handler": "main"}, nil, "does not exist"},
	} {
		err := Prepare(context.Background(), map[string]any{"source": c.source}, &Target{Entity: "function", Kind: c.kind}, Store{})
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: error %v, want %q", c.name, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		for k, v := range c.want {
			if c.source[k] != v {
				t.Errorf("%s: %s = %v, want %v", c.name, k, c.source[k], v)
			}
		}
	}
}

// TestPrepareReadsOnlyWhatIsAllowed checks that the path read is the one Resolve returns.
func TestPrepareReadsOnlyWhatIsAllowed(t *testing.T) {
	t.Chdir(t.TempDir())
	_ = os.WriteFile("asked.py", []byte("asked"), 0o600)
	_ = os.WriteFile("given.py", []byte("x"), 0o600)
	spec := map[string]any{"source": map[string]any{"source": "asked.py", "handler": "main"}}
	if err := Prepare(context.Background(), spec, &Target{Kind: "python"}, Store{Resolve: func(string) (string, error) { return "given.py", nil }}); err != nil {
		t.Fatal(err)
	}
	if got := spec["source"].(map[string]any)["base64"]; got != "eA==" {
		t.Errorf("read %v, want the path returned", got)
	}
	spec = map[string]any{"source": map[string]any{"source": "asked.py", "handler": "main"}}
	refuse := func(string) (string, error) { return "", errors.New("no") }
	if err := Prepare(context.Background(), spec, &Target{Kind: "python"}, Store{Resolve: refuse}); err == nil || spec["source"].(map[string]any)["base64"] != nil {
		t.Errorf("a refused path was read: %v", spec)
	}
}

func TestPrepareFlower(t *testing.T) {
	t.Chdir(t.TempDir())
	_ = os.WriteFile("client.py", []byte("x"), 0o600)
	_ = os.WriteFile("server.py", []byte("y"), 0o600)
	prepare := func(fab map[string]any) error {
		return Prepare(context.Background(), map[string]any{"fab_source": fab}, &Target{Kind: "flower-app"}, Store{})
	}
	fab := map[string]any{"client_src": "client.py", "server_src": "server.py", "clientapp": "app", "serverapp": "app"}
	if err := prepare(fab); err != nil {
		t.Fatal(err)
	}
	if fab["clientbase64"] != "eA==" || fab["serverbase64"] != "eQ==" || fab["client_src"] != nil || fab["server_src"] != nil || fab["clientapp"] != "app" {
		t.Errorf("%v", fab)
	}
	if err := prepare(map[string]any{"source": "git+https://x/y"}); err != nil {
		t.Errorf("a repository: %v", err)
	}
	for fab, want := range map[[2]string]string{{"source", "app"}: "is no Git repository", {"client_src", "no.py"}: "client_src", {"server_src", "x.txt"}: "is not a .py file"} {
		if err := prepare(map[string]any{fab[0]: fab[1]}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v, want %q", fab, err, want)
		}
	}
}

func TestZipFolder(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"main.py", "sub/helper.py", ".env", "sub/.env.local", ".git/config", ".venv/lib/x.py", ".hidden.py"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755)
		_ = os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o600)
	}
	outside := filepath.Join(t.TempDir(), "secret")
	_ = os.WriteFile(outside, []byte("hush"), 0o600)
	if err := os.Symlink(outside, filepath.Join(dir, "link.py")); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "a.zip")
	if err := zipFolder(dir, archive); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var names []string
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	if got := strings.Join(names, " "); got != ".hidden.py main.py sub/helper.py" {
		t.Errorf("archive of %s", got)
	}
	if err := zipFolder(t.TempDir(), archive); err == nil {
		t.Error("an empty folder is no code")
	}
}

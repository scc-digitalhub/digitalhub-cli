// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dhcli/entities/artifact"
	"dhcli/handlers/download"
	"dhcli/handlers/upload"
	"dhcli/internal/corestub"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

func folder(t *testing.T, contents map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range contents {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func status(t *testing.T, stub *corestub.Server, id string) map[string]any {
	t.Helper()
	for _, o := range stub.Objects(base) {
		if o["id"] == id {
			return o["status"].(map[string]any)
		}
	}
	t.Fatalf("no artifact %s", id)
	return nil
}

func TestUploadNewThenAddThenDownload(t *testing.T) {
	stub, store, env := corestub.EnvWithStore(t)
	ctx := context.Background()
	src := folder(t, map[string]string{"a.csv": "1,2", "sub/b.txt": "hello"})

	var out bytes.Buffer
	if err := artifact.Upload(ctx, env, &out, "", upload.Options{Project: "p1", Name: "data", File: src}); err != nil {
		t.Fatal(err)
	}
	prefix := "p1/artifact/data/id1/"
	if keys := store.Keys("datalake"); strings.Join(keys, " ") != prefix+"a.csv "+prefix+"sub/b.txt" {
		t.Errorf("keys %v", keys)
	}
	st := status(t, stub, "id1")
	if st["state"] != "READY" || len(st["files"].([]any)) != 2 {
		t.Errorf("status %v", st)
	}
	if !strings.Contains(out.String(), "uploaded 2 files") {
		t.Errorf("output %q", out.String())
	}

	// READY needs --add; --add refuses existing files without --overwrite, before any change
	err := artifact.Upload(ctx, env, &out, "id1", upload.Options{Project: "p1", File: src})
	if err == nil || !strings.Contains(err.Error(), "--add") {
		t.Errorf("READY without --add: %v", err)
	}
	more := folder(t, map[string]string{"a.csv": "3,4", "c.json": "{}"})
	err = artifact.Upload(ctx, env, &out, "id1", upload.Options{Project: "p1", File: more, Add: true})
	if !errors.Is(err, files.ErrExists) || !strings.Contains(err.Error(), "a.csv") {
		t.Errorf("collision: %v", err)
	}
	if st := status(t, stub, "id1"); st["state"] != "READY" {
		t.Errorf("a refused add changed the state: %v", st)
	}

	if err := artifact.Upload(ctx, env, &out, "id1", upload.Options{Project: "p1", File: more, Add: true, Overwrite: true}); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.Object("datalake", prefix+"a.csv"); got != "3,4" {
		t.Errorf("a.csv = %q", got)
	}
	st = status(t, stub, "id1")
	var paths []string
	for _, f := range st["files"].([]any) {
		paths = append(paths, f.(map[string]any)["path"].(string))
	}
	if st["state"] != "READY" || strings.Join(paths, " ") != "a.csv sub/b.txt c.json" {
		t.Errorf("merged files %v, status %v", paths, st)
	}

	// download by name, into a new folder
	dest := filepath.Join(t.TempDir(), "out")
	out.Reset()
	if err := artifact.Download(ctx, env, &out, "", download.Options{Project: "p1", Name: "data", Destination: dest, Output: "json"}); err != nil {
		t.Fatal(err)
	}
	var got []download.File
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 3 {
		t.Fatalf("downloaded %v %s", err, out.String())
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "sub", "b.txt")); string(b) != "hello" {
		t.Errorf("sub/b.txt = %q", b)
	}
	err = artifact.Download(ctx, env, &out, "id1", download.Options{Project: "p1", Destination: dest})
	if !errors.Is(err, files.ErrExists) || !strings.Contains(err.Error(), "--overwrite") {
		t.Errorf("download over existing files: %v", err)
	}
}

func TestUploadFailureSetsError(t *testing.T) {
	stub, _, env := corestub.EnvWithStore(t)
	stub.Seed(base, map[string]any{"name": "f", "kind": "artifact", "spec": map[string]any{"path": "s3://datalake/x/file.csv"}})
	src := folder(t, map[string]string{"a": "1"})

	// a folder into a file path: refused before any change
	err := artifact.Upload(context.Background(), env, &bytes.Buffer{}, "id1", upload.Options{Project: "p1", File: src})
	if err == nil || status(t, stub, "id1")["state"] != "CREATED" {
		t.Errorf("err %v, status %v", err, status(t, stub, "id1"))
	}

	// a store that fails: ERROR, with the cause
	stub.Seed(base, map[string]any{"name": "g", "kind": "artifact", "spec": map[string]any{"path": "s3://datalake/g/"}})
	bad, _ := corestub.EnvWithBrokenStore(t, stub)
	err = artifact.Upload(context.Background(), bad, &bytes.Buffer{}, "id2", upload.Options{Project: "p1", File: src})
	st := status(t, stub, "id2")
	if err == nil || st["state"] != "ERROR" || st["message"] == nil {
		t.Errorf("err %v, status %v", err, st)
	}
}

// TestUploadInterruptedSetsError checks that an interrupted upload stops and leaves the artifact
// in ERROR, not UPLOADING: the final state is sent although the context is cancelled.
func TestUploadInterruptedSetsError(t *testing.T) {
	stub, _, env := corestub.EnvWithStore(t)
	stub.Seed(base, map[string]any{"name": "f", "kind": "artifact", "spec": map[string]any{"path": "s3://datalake/f/"}})
	src := folder(t, map[string]string{"a": "1", "b": "2", "c": "3"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	written := 0
	o := upload.Options{Project: "p1", File: src, Progress: func(p files.Progress) {
		if p.FileDone {
			written++
			cancel() // Ctrl+C once the first file is written
		}
	}}
	err := artifact.Upload(ctx, env, &bytes.Buffer{}, "id1", o)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v, want context.Canceled", err)
	}
	if written != 1 {
		t.Errorf("%d files written after the interruption, want 1", written)
	}
	st := status(t, stub, "id1")
	if msg, _ := st["message"].(string); st["state"] != "ERROR" || !strings.Contains(msg, "interrupted after writing 1 file(s)") {
		t.Errorf("status %v", st)
	}
}

func TestUploadInsideRunRelatesToIt(t *testing.T) {
	stub, _, env := corestub.EnvWithStore(t)
	stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": "python+job:run"})
	env.SetRunID("id1")
	src := folder(t, map[string]string{"a": "1"})
	if err := artifact.Upload(context.Background(), env, &bytes.Buffer{}, "", upload.Options{Project: "p1", Name: "n", File: filepath.Join(src, "a")}); err != nil {
		t.Fatal(err)
	}
	created := stub.Objects(base)[0]
	rels := created["metadata"].(map[string]any)["relationships"].([]any)
	rel := rels[0].(map[string]any)
	if rel["type"] != "produced_by" || rel["dest"] != "store://p1/run/python+job:run/r:id1" {
		t.Errorf("relationships %v", rels)
	}
}

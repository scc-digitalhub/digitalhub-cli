// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dhcli/internal/corestub"
	"dhcli/pkg"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// dhcli runs the command line args against stub, as the binary does, and returns its output.
func dhcli(t *testing.T, stub *corestub.Server, args ...string) (string, error) {
	t.Helper()
	out, _, err := dhcliWith(t, stub, setup{}, args...)
	return out, err
}

// setup is what a run of dhcliWith adds to the default one.
type setup struct {
	ini   string // lines appended to the environment's section
	stdin string
	// mode, when set, is given to the ini file after writing it; its folder is then read-only.
	mode os.FileMode
}

// dhcliWith runs the command line args against stub, with the ini file and standard input of
// with, and returns its output and the path of the ini file.
func dhcliWith(t *testing.T, stub *corestub.Server, with setup, args ...string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	ini := fmt.Sprintf(`[DEFAULT]
current_environment = test

[test]
dhcore_endpoint = %s
dhcore_api_version = v1
dhcore_api_level = 10
dhcore_access_token = t
updated_environment = %s
%s`, stub.URL, time.Now().UTC().Format(time.RFC3339), with.ini)
	path := filepath.Join(dir, "config.ini")
	if err := os.WriteFile(path, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}
	if with.mode != 0 {
		readOnly(t, dir)
		if err := os.Chmod(path, with.mode); err != nil {
			t.Fatal(err)
		}
	}
	out, err := execute(t, path, with.stdin, args...)
	return out, path, err
}

// execute runs the command line args with the ini file at path, which may not exist, and
// standard input stdin, and returns its output.
func execute(t *testing.T, path, stdin string, args ...string) (string, error) {
	t.Helper()
	t.Setenv("DH_CONFIG", path)
	t.Setenv("PROJECT_NAME", "")
	// Viper is global: values set by an earlier run (tokens of a login) would leak into this one.
	viper.Reset()

	var out bytes.Buffer
	root := pkg.Root()
	resetFlags(root)
	root.SetArgs(args)
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(stdin))
	err := root.ExecuteContext(context.Background())
	return out.String(), err
}

// readOnly makes dir read-only until the test ends; the test is skipped where permissions are
// not enforced (root).
func readOnly(t *testing.T, dir string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("permissions are not enforced for root")
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

func TestCommandLine(t *testing.T) {
	stub := corestub.New(t)

	if out, err := dhcli(t, stub, "create", "artifact", "-p", "p1", "-n", "a1", "--labels", "x,y", "--path", "s3://b/a1.csv"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(stub.Last("POST").Body), &sent)
	if sent["name"] != "a1" || sent["spec"].(map[string]any)["path"] != "s3://b/a1.csv" {
		t.Errorf("create sent %v", sent)
	}

	out, err := dhcli(t, stub, "get", "artifacts", "-p", "p1", "-n", "a1", "-o", "json")
	if err != nil || !strings.Contains(out, `"id": "id1"`) {
		t.Errorf("get: %v\n%s", err, out)
	}

	stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": "python+job:run", "status": map[string]any{"state": "RUNNING"}})
	out, err = dhcli(t, stub, "stop", "id2", "-p", "p1")
	if err != nil || !strings.Contains(out, "stopped, state STOPPED") {
		t.Errorf("stop: %v\n%s", err, out)
	}

	out, err = dhcli(t, stub, "get", "artifact", "-p", "p1", "id1")
	if err != nil || !strings.Contains(out, "Name") {
		t.Errorf("get by id after get by name: %v\n%s", err, out)
	}
	if _, err := dhcli(t, stub, "get", "artifact", "-p", "p1", "-o", "xml", "id1"); err == nil || !strings.Contains(err.Error(), "unknown output format") {
		t.Errorf("bad format: %v", err)
	}
	if _, err := dhcli(t, stub, "run", "function", "-p", "p1", "-n", "f"); err == nil || !strings.Contains(err.Error(), "task") {
		t.Errorf("run without --task: %v", err)
	}

	stub.Seed("/-/p1/functions", map[string]any{"name": "f", "kind": "python"})
	out, err = dhcli(t, stub, "run", "python+job", "-p", "p1", "-n", "f")
	if err != nil {
		t.Fatalf("run <task>: %v\n%s", err, out)
	}
	post := stub.Last("POST")
	if post.Path != "/-/p1/runs" || !strings.Contains(post.Body, `"task":"python+job"`) || !strings.Contains(post.Body, `"function":"python://p1/f:`) {
		t.Errorf("run <task> sent %s %s", post.Path, post.Body)
	}

	stub.Seed("/-/p1/runs", map[string]any{"name": "s", "kind": "python+serve:run",
		"spec":   map[string]any{"task": "python+serve://p1/f", "function": "python://p1/f:id3"},
		"status": map[string]any{"state": "RUNNING", "service": map[string]any{"url": "f.svc:8080"}}})
	out, err = dhcli(t, stub, "services", "-p", "p1")
	if err != nil || !strings.Contains(out, "f.svc:8080") || strings.Contains(out, "python+job:run") {
		t.Errorf("services: %v\n%s", err, out)
	}

	if _, err := dhcli(t, stub, "proxy", "-p", "p1", "-f", "f", "-n", "s"); err == nil || !strings.Contains(err.Error(), "function") {
		t.Errorf("proxy -f is --function: %v", err)
	}
}

// TestDeleteWaits checks the delete flags: waiting is the default, --wait=false returns while
// Core is still deleting, --timeout gives up.
func TestDeleteWaits(t *testing.T) {
	stub := corestub.New(t)
	stub.Seed("/-/p1/artifacts", map[string]any{"name": "a1", "kind": "artifact"})
	out, err := dhcli(t, stub, "delete", "artifact", "id1", "-p", "p1", "-y")
	if err != nil || out != "Deleted artifact id1.\n" {
		t.Errorf("deleted at once: %v %q", err, out)
	}

	// an entity Core keeps DELETING
	stub.Handle("DELETE", "/-/p1/artifacts/id9", func(w http.ResponseWriter, r *http.Request) {})
	stub.Handle("GET", "/-/p1/artifacts/id9", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"id9","name":"a9","kind":"artifact","status":{"state":"DELETING"}}`))
	})
	out, err = dhcli(t, stub, "delete", "artifact", "id9", "-p", "p1", "-y", "--wait=false")
	if err != nil || !strings.Contains(out, "Deletion of artifact id9 started, state DELETING") {
		t.Errorf("--wait=false: %v %q", err, out)
	}
	out, err = dhcli(t, stub, "delete", "artifact", "id9", "-p", "p1", "-y", "--timeout", "50ms")
	if err == nil || !strings.Contains(err.Error(), "not completed after 50ms") || !strings.Contains(out, "Waiting for Core to delete artifact id9") {
		t.Errorf("--timeout: %v %q", err, out)
	}
	if _, err := dhcli(t, stub, "delete", "artifact", "id9", "-p", "p1", "-y", "--wait=false", "--timeout", "1s"); err == nil {
		t.Error("--timeout with --wait=false must fail")
	}
}

// TestUnknownEntity checks that a verb refuses an entity it does not have, before reading the
// flags of its entities or the configuration, and prints its help without one.
func TestUnknownEntity(t *testing.T) {
	stub := corestub.New(t)
	for _, args := range [][]string{
		{"get", "artifcat", "id1"},
		{"get", "artifcat", "id1", "-o", "json", "-p", "p1"},
		{"upload", "artifcat", "-p", "p1"},
	} {
		_, err := dhcli(t, stub, args...)
		if err == nil || !strings.Contains(err.Error(), `unknown entity "artifcat" for "dhcli `+args[0]+`" (did you mean artifact?)`) {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, err := dhcli(t, stub, "download", "foo"); err == nil || !strings.HasSuffix(err.Error(), "use one of: artifact, dataitem, model") {
		t.Errorf("download foo: %v", err)
	}
	for _, args := range [][]string{{"get"}, {"get", "--bogus"}} {
		out, err := dhcli(t, stub, args...)
		if err != nil || !strings.Contains(out, "Available Commands") {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
	}
	if n := len(stub.Requests); n != 0 {
		t.Errorf("%d requests to Core", n)
	}
}

// resetFlags sets every flag back to its default: cobra keeps the values of an earlier run.
func resetFlags(c *cobra.Command) {
	reset := func(f *pflag.Flag) {
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
		f.Changed = false
	}
	c.Flags().VisitAll(reset)
	c.PersistentFlags().VisitAll(reset)
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

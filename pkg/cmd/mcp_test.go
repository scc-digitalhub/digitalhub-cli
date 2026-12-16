// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"dhcli/internal/corestub"
)

// buildDhcli builds the dhcli binary once per test into a temp dir.
func buildDhcli(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "dhcli")
	out, err := exec.Command("go", "build", "-o", bin, "dhcli").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// writeIni writes an environment called "test" pointing at endpoint.
func writeIni(t *testing.T, endpoint string) string {
	t.Helper()
	ini := strings.Join([]string{
		"[DEFAULT]",
		"current_environment = test",
		"",
		"[test]",
		"dhcore_endpoint = " + endpoint,
		"dhcore_api_version = v1",
		"dhcore_api_level = 10",
		"updated_environment = " + time.Now().UTC().Format(time.RFC3339),
		"dhcore_access_token = test-token",
		"dhcore_expires_at = " + time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		"",
	}, "\n")
	path := filepath.Join(t.TempDir(), ".dhcore.ini")
	if err := os.WriteFile(path, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// isolatedEnv returns the process environment with DH_CONFIG set and HOME
// pointing at an empty directory, so no real configuration is read.
func isolatedEnv(t *testing.T, iniPath string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "DH_CONFIG=") && !strings.HasPrefix(kv, "HOME=") && !strings.HasPrefix(strings.ToUpper(kv), "DHCORE_") {
			env = append(env, kv)
		}
	}
	return append(env, "DH_CONFIG="+iniPath, "HOME="+t.TempDir())
}

// mcpProcess is a running `dhcli mcp` driven over its stdin and stdout.
type mcpProcess struct {
	t      *testing.T
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	stderr *bytes.Buffer
}

// startMCP starts `dhcli mcp -e test <extra...>` and completes the handshake.
func startMCP(t *testing.T, bin, iniPath string, extra ...string) *mcpProcess {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"mcp", "-e", "test"}, extra...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = isolatedEnv(t, iniPath)
	stdin, _ := cmd.StdinPipe()
	stdoutPipe, _ := cmd.StdoutPipe()
	p := &mcpProcess{t: t, cmd: cmd, stdin: stdin, stderr: &bytes.Buffer{}}
	cmd.Stderr = p.stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p.stdout = bufio.NewScanner(stdoutPipe)
	p.stdout.Buffer(make([]byte, 1<<20), 1<<20)

	p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`)
	if init := p.recv(); init["result"] == nil {
		t.Fatalf("initialize failed: %v", init)
	}
	p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return p
}

func (p *mcpProcess) send(msg string) {
	p.t.Helper()
	if _, err := io.WriteString(p.stdin, msg+"\n"); err != nil {
		p.t.Fatalf("write: %v", err)
	}
}

// recv reads one stdout line, failing unless it is a JSON-RPC message.
func (p *mcpProcess) recv() map[string]any {
	p.t.Helper()
	if !p.stdout.Scan() {
		p.t.Fatalf("stdout closed early; stderr:\n%s", p.stderr.String())
	}
	var m map[string]any
	if err := json.Unmarshal(p.stdout.Bytes(), &m); err != nil || m["jsonrpc"] != "2.0" {
		p.t.Fatalf("stdout line is not JSON-RPC: %q", p.stdout.Text())
	}
	return m
}

// toolNames lists the tools the server offers.
func (p *mcpProcess) toolNames(id int) []string {
	p.t.Helper()
	p.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/list"}`, id))
	result, _ := p.recv()["result"].(map[string]any)
	tools, _ := result["tools"].([]any)
	var names []string
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	return names
}

// close closes stdin and checks that every remaining stdout line is JSON-RPC
// and that the process exits with code 0.
func (p *mcpProcess) close() {
	p.t.Helper()
	_ = p.stdin.Close()
	for p.stdout.Scan() {
		var m map[string]any
		if err := json.Unmarshal(p.stdout.Bytes(), &m); err != nil {
			p.t.Errorf("stdout line is not JSON-RPC: %q", p.stdout.Text())
		}
	}
	done := make(chan error, 1)
	go func() { done <- p.cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			p.t.Errorf("exit: %v; stderr:\n%s", err, p.stderr.String())
		}
	case <-time.After(10 * time.Second):
		_ = p.cmd.Process.Kill()
		p.t.Fatal("dhcli mcp did not exit after stdin was closed")
	}
}

func TestMCPCommandWritesOnlyJSONRPCToStdout(t *testing.T) {
	bin := buildDhcli(t)
	stub := corestub.New(t)
	fn := stub.Seed("/-/demo/functions", map[string]any{"name": "my-fn", "kind": "python"})
	iniPath := writeIni(t, stub.URL)

	for _, extra := range [][]string{nil, {"--debug"}} {
		t.Run(strings.Join(append([]string{"mcp"}, extra...), " "), func(t *testing.T) {
			p := startMCP(t, bin, iniPath, extra...)

			if names := p.toolNames(2); !slices.Equal(names, []string{"get_entity", "get_resource_metrics", "get_run_logs", "list_entities", "wait_run"}) {
				t.Fatalf("tools = %v, want only the read tools", names)
			}
			p.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_entity","arguments":{"entity":"function","project":"demo","id":%q}}}`, fn["id"]))
			call := p.recv()
			result, _ := call["result"].(map[string]any)
			structured, _ := result["structuredContent"].(map[string]any)
			if result["isError"] == true || structured["name"] != "my-fn" {
				t.Fatalf("tools/call result = %v; stderr:\n%s", call, p.stderr.String())
			}
			p.close()

			if !strings.Contains(p.stderr.String(), `environment "test"`) || !strings.Contains(p.stderr.String(), "read-only") {
				t.Errorf("stderr has no startup line naming the environment and the mode:\n%s", p.stderr.String())
			}
		})
	}
}

func TestMCPCommandAllowWriteOffersTheWriteTools(t *testing.T) {
	bin := buildDhcli(t)
	stub := corestub.New(t)

	p := startMCP(t, bin, writeIni(t, stub.URL), "--allow-write")
	names := p.toolNames(2)
	p.close()

	for _, want := range []string{"create_entity", "run_function", "run_workflow", "start_trigger", "upload_files"} {
		if !slices.Contains(names, want) {
			t.Errorf("tools = %v, want %s", names, want)
		}
	}
	if !strings.Contains(p.stderr.String(), "read-write") {
		t.Errorf("stderr does not announce read-write mode:\n%s", p.stderr.String())
	}
}

func TestMCPCommandFailsWithoutAnEnvironment(t *testing.T) {
	bin := buildDhcli(t)
	cmd := exec.Command(bin, "mcp")
	cmd.Dir = t.TempDir()
	cmd.Env = isolatedEnv(t, filepath.Join(t.TempDir(), "missing.ini"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.Stdin = strings.NewReader("")

	if err := cmd.Run(); err == nil {
		t.Fatalf("want a failure; stderr:\n%s", stderr.String())
	}
	if !strings.Contains(strings.ToLower(stderr.String()), "no environment") {
		t.Errorf("stderr = %q, want it to say no environment is configured", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", stdout.String())
	}
}

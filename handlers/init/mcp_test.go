// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"dhcli/keys"

	"github.com/spf13/viper"
)

func TestRegisterMCPServer(t *testing.T) {
	t.Chdir(t.TempDir())
	register := func(env string, overwrite bool) (string, string) {
		t.Helper()
		var w bytes.Buffer
		if err := registerMCPServer(&w, env, overwrite); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(mcpConfigName)
		return string(data), w.String()
	}
	got, _ := register("dev", false)
	if !strings.Contains(got, `"-e",`) || !strings.Contains(got, `"dev"`) || strings.Contains(got, "--allow-write") {
		t.Errorf("new file:\n%s", got)
	}
	_ = os.WriteFile(mcpConfigName, []byte(`{"other":1,"mcpServers":{"x":{"command":"x"},"dhcli":{"command":"dhcli","args":["mcp","--allow-write"]}}}`), 0o600)
	if got, note := register("dev", false); !strings.Contains(got, "--allow-write") || !strings.Contains(note, "kept as it is") {
		t.Errorf("a changed registration is kept:\n%s%s", got, note)
	}
	if got, _ := register("", true); strings.Contains(got, "--allow-write") || strings.Contains(got, "-e") || !strings.Contains(got, `"x"`) || !strings.Contains(got, `"other"`) {
		t.Errorf("overwritten:\n%s", got)
	}
	_ = os.WriteFile(mcpConfigName, []byte(`{`), 0o600)
	if err := registerMCPServer(&bytes.Buffer{}, "dev", true); err == nil {
		t.Error("a broken file is replaced")
	}
	// a link, also to nothing, is not written through
	_ = os.Remove(mcpConfigName)
	if err := os.Symlink("elsewhere.json", mcpConfigName); err != nil {
		t.Fatal(err)
	}
	if err := registerMCPServer(&bytes.Buffer{}, "dev", true); err == nil {
		t.Error("a link is written through")
	}
	if _, err := os.Stat("elsewhere.json"); err == nil {
		t.Error("the target of the link was created")
	}
}

// TestRunMCP installs the whole workspace.
func TestRunMCP(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"dhcore_version":"0.16.1"}`)) }))
	defer core.Close()
	t.Chdir(t.TempDir())
	viper.Set(keys.DhCoreEndpoint, core.URL)
	defer viper.Reset()
	if err := Run(io.Discard, Options{Venv: true, MCP: true}); err == nil || !strings.Contains(err.Error(), "requires the agent step") {
		t.Errorf("--mcp without the agent step: %v", err)
	}
	for range 2 { // again changes nothing
		if err := Run(io.Discard, Options{Environment: "dev", Agent: true, MCP: true}); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"AGENTS.md", "CLAUDE.md", ".mcp.json", ".agents/skills/dh-data-and-storage/SKILL.md", ".claude/skills/dh-data-and-storage/SKILL.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Error(err)
		}
	}
	router, _ := os.ReadFile("AGENTS.md")
	if !strings.Contains(string(router), "scc-digitalhub/docs/0.16/knowledge") {
		t.Error("the knowledge is not the one of the version of Core")
	}
	if ignored, _ := os.ReadFile(".gitignore"); string(ignored) != "AGENTS.md\nCLAUDE.md\n.agents/skills/\n.claude/skills/\n" {
		t.Errorf(".gitignore:\n%s", ignored)
	}
	// after an upgrade, the templates of this dhcli replace the older ones
	_ = os.WriteFile("AGENTS.md", []byte("old"), 0o600)
	if err := Run(io.Discard, Options{Environment: "dev", Agent: true, MCP: true}); err == nil {
		t.Error("a changed file is replaced without --overwrite")
	}
	if err := Run(io.Discard, Options{Environment: "dev", Agent: true, MCP: true, Overwrite: true}); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile("AGENTS.md"); string(now) != string(router) {
		t.Error("--overwrite kept the old templates")
	}
}

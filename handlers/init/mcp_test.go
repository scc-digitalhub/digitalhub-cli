// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMergeMCPServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".mcp.json")
	if err := os.WriteFile(path, []byte(`{"mcpServers": {"other": {"type": "stdio", "command": "x"}}, "extra": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	server := mcpServer{Type: "http", URL: "https://core/mcp"}
	if err := mergeMCPServer(path, "dev", server, false); err != nil {
		t.Fatal(err)
	}
	if err := mergeMCPServer(path, "dev", server, false); err == nil {
		t.Error("replaced an existing server without overwrite")
	}
	server.URL = "https://core2/mcp"
	if err := mergeMCPServer(path, "dev", server, true); err != nil {
		t.Fatal(err)
	}

	var got struct {
		McpServers map[string]map[string]any `json:"mcpServers"`
		Extra      int                       `json:"extra"`
	}
	content, _ := os.ReadFile(path)
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if got.Extra != 1 || got.McpServers["other"]["command"] != "x" || got.McpServers["dev"]["url"] != "https://core2/mcp" {
		t.Errorf("unexpected file: %s", content)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("permissions %v, want 0600", info.Mode().Perm())
	}

	if err := os.WriteFile(path, []byte(`[]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := mergeMCPServer(path, "dev", server, true); err == nil {
		t.Error("replaced a file that is not a JSON object")
	}
}

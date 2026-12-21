// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"os"
	"path/filepath"
	"testing"

	"dhcli/templates"
)

func TestKnowledgeRelPath(t *testing.T) {
	for name, want := range map[string]string{
		"knowledge/runtimes/vllmserve.md":   "runtimes/vllmserve.md",
		"./knowledge/llms.txt":              "llms.txt",
		"knowledge/../AGENTS.md":            "",
		"knowledge/a/../../x.md":            "",
		"/knowledge/x.md":                   "",
		"other/x.md":                        "",
		"knowledge/script.sh":               "",
		`knowledge\x.md`:                    "",
		"knowledge/runtimes/../entities.md": "entities.md",
	} {
		got, ok := knowledgeRelPath(name)
		if got != want || ok != (want != "") {
			t.Errorf("knowledgeRelPath(%q) = %q, %v; want %q", name, got, ok, want)
		}
	}
}

// A new knowledge base replaces the installed one whole, and nothing else in .agents; a failed
// install puts the previous one back.
func TestInstallReplacesKnowledge(t *testing.T) {
	root := t.TempDir()
	write := func(path, content string) {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	exists := func(path string) bool {
		_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(path)))
		return err == nil
	}
	write(".agents/knowledge/old/removed.md", "old")
	write(".agents/knowledge/index.md", "edited")
	write(".agents/skills/mine/SKILL.md", "mine")

	w := &agentWorkspace{
		root:           root,
		templateSource: templates.SourceInfo{Kind: "remote"},
		files:          map[string]string{".agents/knowledge/index.md": "new", ".agents/knowledge/cli/a.md": "a"},
	}
	if err := w.install(); err != nil {
		t.Fatal(err)
	}
	if exists(".agents/knowledge/old") || exists(knowledgeBackup) || !exists(".agents/skills/mine/SKILL.md") {
		t.Fatal("knowledge not replaced whole, backup left, or other files touched")
	}
	if b, _ := os.ReadFile(filepath.Join(root, ".agents", "knowledge", "index.md")); string(b) != "new" {
		t.Fatalf("index.md = %q", b)
	}

	// a write that fails after the folder was cleared (cli as a file, then as a folder): the previous
	// knowledge comes back
	w.files = map[string]string{
		".agents/knowledge/index.md": "newer", ".agents/knowledge/cli": "file", ".agents/knowledge/cli/a.md": "a",
	}
	if err := w.install(); err == nil {
		t.Fatal("install of cli as a file and a folder succeeded")
	}
	if b, _ := os.ReadFile(filepath.Join(root, ".agents", "knowledge", "index.md")); string(b) != "new" || !exists(".agents/knowledge/cli/a.md") || exists(knowledgeBackup) {
		t.Fatalf("previous knowledge not restored: index.md = %q", b)
	}
}

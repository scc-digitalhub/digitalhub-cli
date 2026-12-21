// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"dhcli/templates"
)

// Every skill goes to both skill directories; only the installed skills under .claude/skills are
// ignored, so the user's own Claude Code skills stay tracked.
func TestAgentWorkspaceSkills(t *testing.T) {
	files, err := templates.Render("https://docs.example")
	if err != nil {
		t.Fatal(err)
	}
	if files[".agents/skills/dh-troubleshoot-run/SKILL.md"] == "" ||
		files[".agents/skills/dh-troubleshoot-run/SKILL.md"] != files[".claude/skills/dh-troubleshoot-run/SKILL.md"] {
		t.Fatal("skill not rendered identically into .agents/skills and .claude/skills")
	}
	paths := (&agentWorkspace{files: files, knowledgeErr: errors.New("offline")}).ignorePaths()
	if !reflect.DeepEqual(paths[:3], []string{"AGENTS.md", "CLAUDE.md", ".agents/skills"}) {
		t.Fatalf("ignore paths start with %v", paths[:3])
	}
	skills := 0
	for path := range files {
		if strings.HasPrefix(path, ".agents/skills/") && strings.HasSuffix(path, "/SKILL.md") {
			skills++
		}
	}
	for _, path := range paths[3:] {
		if !strings.HasPrefix(path, ".claude/skills/dh-") || strings.Count(path, "/") != 2 {
			t.Fatalf("unexpected ignore path %q", path)
		}
	}
	if len(paths[3:]) != skills {
		t.Fatalf("%d .claude/skills ignore paths for %d skills", len(paths[3:]), skills)
	}
}

func TestDocsBranches(t *testing.T) {
	cases := map[string][]string{
		"0.16":         {"0.16"},
		"0.16.0":       {"0.16"},
		"0.16.1":       {"0.16.1", "0.16"},
		"v0.16.3":      {"0.16.3", "0.16.2", "0.16.1", "0.16"},
		"0.17.1-beta2": {"0.17.1", "0.17"},
	}
	for version, want := range cases {
		got, err := docsBranches(version)
		if err != nil {
			t.Fatalf("docsBranches(%q): %v", version, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("docsBranches(%q) = %v, want %v", version, got, want)
		}
	}
	if _, err := docsBranches("latest"); err == nil {
		t.Error("docsBranches(\"latest\") should fail")
	}
}

func TestDocsBranchProbesPatchBranches(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/0.16.1/knowledge/llms.txt" {
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	cases := map[string]string{
		"0.16.3": "0.16.1", // no knowledge on 0.16.3 and 0.16.2
		"0.16.1": "0.16.1",
		"0.16.0": "0.16",
		"0.17.2": "0.17", // no patch branch: the minor branch, unprobed
	}
	for version, want := range cases {
		got, err := docsBranch(server.Client(), server.URL, version)
		if err != nil {
			t.Fatalf("docsBranch(%q): %v", version, err)
		}
		if got != want {
			t.Errorf("docsBranch(%q) = %q, want %q", version, got, want)
		}
	}
}

// The docs version Core publishes wins over probing, and must be a plain path segment.
func TestSelectDocsBranchPrefersCore(t *testing.T) {
	if got, err := selectDocsBranch(nil, "0.16.2", "0.16.1"); err != nil || got != "0.16.1" {
		t.Errorf("selectDocsBranch with docs_version = %q, %v", got, err)
	}
	if _, err := selectDocsBranch(nil, "0.16.2", "../main"); err == nil {
		t.Error("docs_version ../main accepted")
	}
}

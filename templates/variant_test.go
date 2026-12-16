// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package templates

import (
	"path"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// toolCommand matches the dhcli commands that an MCP tool covers.
var toolCommand = regexp.MustCompile(`dhcli (create|get|run|update|delete|upload|download|log|list|metrics|stop|resume)\b`)

const testDocs = "https://raw.githubusercontent.com/scc-digitalhub/docs/0.16"

func skillNames(t *testing.T, files map[string]string, dir string) []string {
	t.Helper()
	var names []string
	for p := range files {
		if rest, ok := strings.CutPrefix(p, dir+"/"); ok {
			if path.Base(rest) != "SKILL.md" || strings.Count(rest, "/") != 1 {
				t.Errorf("unexpected file under %s: %s", dir, p)
				continue
			}
			names = append(names, path.Dir(rest))
		}
	}
	sort.Strings(names)
	return names
}

func TestRenderMCP(t *testing.T) {
	files, info, err := RenderMCP(testDocs)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsCurrent() || info.Kind == "remote" {
		t.Errorf("source %v: want the built-in one, which may replace installed files", info)
	}
	if !strings.Contains(files["AGENTS.md"], "MCP edition") || !strings.Contains(files["CLAUDE.md"], "\n@AGENTS.md\n") {
		t.Error("not the MCP router")
	}
	cli, err := Render(testDocs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cli["AGENTS.md"], "MCP edition") {
		t.Error("the CLI edition has the MCP router")
	}
	want := strings.Join(skillNames(t, cli, SkillsDir), ",")
	for _, dir := range []string{SkillsDir, ClaudeSkillsDir} {
		if got := strings.Join(skillNames(t, files, dir), ","); got != want {
			t.Errorf("MCP skills in %s: %v, want %v", dir, got, want)
		}
	}
	for p, content := range files {
		if strings.Contains(content, "base64 -i") || strings.Contains(content, "before_line") || strings.Contains(content, "next_offset") {
			t.Errorf("%s describes tools that changed", p)
		}
	}
	nameLine := regexp.MustCompile(`(?m)^name: (\S+)$`)
	for p, content := range files {
		if strings.Contains(content, "<%DOCS%>") || strings.Contains(content, "{{DOCS}}") {
			t.Errorf("%s keeps a docs placeholder", p)
		}
		if !strings.HasPrefix(p, ".claude/skills/") {
			continue
		}
		m := nameLine.FindStringSubmatch(content)
		if m == nil || m[1] != path.Base(path.Dir(p)) {
			t.Errorf("%s: frontmatter name %v does not match its folder", p, m)
		}
		if !strings.Contains(content, testDocs+"/knowledge/") {
			t.Errorf("%s has no pinned knowledge link", p)
		}
		// The MCP skills act through tools: they name no dhcli command that a tool covers, but the
		// one with which the user sets the value of a secret.
		content = strings.ReplaceAll(strings.ReplaceAll(content, "dhcli create secret", ""), "dhcli update secret", "")
		if m := toolCommand.FindString(content); m != "" {
			t.Errorf("%s tells the agent to run %q", p, m)
		}
	}
}

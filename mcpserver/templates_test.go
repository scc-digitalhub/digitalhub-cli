// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"dhcli/internal/corestub"
	"dhcli/templates"
)

// TestTemplatesNameTheTools checks that the skills and the router name only tools the server has,
// and the router all of them.
func TestTemplatesNameTheTools(t *testing.T) {
	_, env := corestub.Env(t)
	tools := toolNames(t, session(t, env, true))
	files, _, err := templates.RenderMCP("https://docs")
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile("`((?:get|list|create|update|delete|run|wait|stop|resume|start|upload|download)_[a-z_]+)`")
	for path, content := range files {
		for _, m := range named.FindAllStringSubmatch(content, -1) {
			if !slices.Contains(tools, m[1]) {
				t.Errorf("%s names the tool %s, which the server does not have", path, m[1])
			}
		}
	}
	for _, tool := range tools {
		if !strings.Contains(files["AGENTS.md"], "`"+tool+"`") {
			t.Errorf("AGENTS.md does not name %s", tool)
		}
	}
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"os"
	"path/filepath"
	"testing"
)

// TestOneFolderInsideAnother checks that what is refused in a folder is refused whatever other
// folder it is also in, in any order.
func TestOneFolderInsideAnother(t *testing.T) {
	ws, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hooks, settings := filepath.Join(ws, ".git", "hooks"), filepath.Join(ws, ".claude")
	for _, dir := range []string{hooks, settings} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(hooks, "x"), nil, 0o600)
	for _, d := range []directories{{ws, hooks, settings}, {hooks, settings, ws}} {
		if _, err := d.code(filepath.Join(hooks, "x")); err == nil {
			t.Errorf("%v: a file in .git is read", d)
		}
		if err := d.writable(filepath.Join(settings, "settings.json")); err == nil {
			t.Errorf("%v: the settings of an agent are written", d)
		}
		if err := d.writable(filepath.Join(ws, "data", "a.csv")); err != nil {
			t.Errorf("%v: %v", d, err)
		}
	}
}

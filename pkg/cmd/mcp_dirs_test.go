// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestDefaultDirs checks that the home folder, and what is above it, are not opened without being
// asked.
func TestDefaultDirs(t *testing.T) {
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(top, "users", "me")
	project := filepath.Join(home, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for wd, want := range map[string][]string{project: {project}, home: nil, filepath.Dir(home): nil, filepath.VolumeName(top) + string(filepath.Separator): nil} {
		t.Chdir(wd)
		if got := defaultDirs(nil); !slices.Equal(got, want) {
			t.Errorf("started in %s: %v, want %v", wd, got, want)
		}
		if got := defaultDirs([]string{"x"}); !slices.Equal(got, []string{"x"}) {
			t.Errorf("--dir x: %v", got)
		}
	}
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"slices"
	"testing"
)

func TestCoreMinorRange(t *testing.T) {
	for _, c := range []struct{ in, cur, next string }{
		{"0.16.2", "0.16", "0.17"},
		{"0.16", "0.16", "0.17"},
		{"1.9.0-SNAPSHOT", "1.9", "1.10"},
	} {
		cur, next, err := coreMinorRange(c.in)
		if err != nil || cur != c.cur || next != c.next {
			t.Errorf("coreMinorRange(%q) = %q, %q, %v; want %q, %q", c.in, cur, next, err, c.cur, c.next)
		}
	}
	for _, in := range []string{"", "0", "x.16", "0.x.1"} {
		if _, _, err := coreMinorRange(in); err == nil {
			t.Errorf("coreMinorRange(%q) succeeded, want error", in)
		}
	}
}

func TestSelectPython(t *testing.T) {
	supported := []string{"3.10", "3.11", "3.12"}
	has := func(names ...string) func(string) bool {
		return func(n string) bool { return slices.Contains(names, n) }
	}
	for _, c := range []struct {
		name      string
		supported []string
		requested string
		local     string
		uv        bool
		path      func(string) bool
		want      string // "" means an error
	}{
		{"no list, python3", nil, "", "3.13", false, has(), "python3"},
		{"no list, too old", nil, "", "3.8", false, has(), ""},
		{"no list, no python3", nil, "", "", true, has(), ""},
		{"supported python3", supported, "", "3.11", true, has(), "python3"},
		{"uv gets highest", supported, "", "3.14", true, has(), "3.12"},
		{"highest on path", supported, "", "3.14", false, has("python3.10", "python3.11"), "python3.11"},
		{"none on path", supported, "", "3.14", false, has(), ""},
		{"requested unsupported", supported, "3.14", "3.14", true, has(), ""},
		{"requested with uv", supported, "3.10", "3.12", true, has(), "3.10"},
		{"requested is python3", supported, "3.12", "3.12", false, has(), "python3"},
		{"requested on path", supported, "3.10", "3.12", false, has("python3.10"), "python3.10"},
		{"requested missing", supported, "3.10", "3.12", false, has(), ""},
		{"requested, no list", nil, "3.9", "", true, has(), "3.9"},
	} {
		got, err := selectPython(c.supported, c.requested, c.local, c.uv, c.path)
		if c.want == "" && err == nil {
			t.Errorf("%s: got %q, want error", c.name, got)
		} else if c.want != "" && (err != nil || got != c.want) {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

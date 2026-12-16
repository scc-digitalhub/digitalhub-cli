// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package storekey

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]Key{
		"store://p":                              {Project: "p", Entity: "project", Name: "p", ID: "p"},
		"store://p/":                             {Project: "p", Entity: "project", Name: "p", ID: "p"},
		"store://p/function/python/f:1":          {"p", "function", "python", "f", "1"},
		"store://p/function/python/f":            {"p", "function", "python", "f", ""},
		"store://p/run/python+job:run/otter:1":   {"p", "run", "python+job:run", "otter", "1"},
		"store://p/run/python+job:run/1":         {"p", "run", "python+job:run", "", "1"},
		"store://p/run/python+job:run/1:1":       {"p", "run", "python+job:run", "1", "1"},
		"store://p/run/python+job:run/otter:1:1": {"p", "run", "python+job:run", "otter", "1"},
		"store://p/task/python+job/1":            {"p", "task", "python+job", "", "1"},
		"store://p/extension/note/1":             {"p", "extension", "note", "", "1"},
	} {
		if got, err := Parse(in); err != nil || got != want {
			t.Errorf("%s: %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "p", "python://p/f:1", "store://", "store://p/function", "store://p/function/python", "store://p//python/f", "store://p/function/python/:1", "store://p/function/python/f:", "store://p/a/b/c/d"} {
		if k, err := Parse(in); err == nil {
			t.Errorf("%q: %+v, want an error", in, k)
		}
	}
}

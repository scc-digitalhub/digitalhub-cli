// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"fmt"
	"strings"
	"testing"

	"dhcli/internal/corestub"
)

// TestListLimit checks that --limit reads one page, and that without it every page is read, the
// oldest update first, as before.
func TestListLimit(t *testing.T) {
	stub := corestub.New(t)
	for i := range 450 {
		stub.Seed("/-/p1/runs", map[string]any{"name": fmt.Sprint("r", i), "kind": "python+job:run"})
	}
	for args, want := range map[string]struct {
		requests, rows int
		sort, page     string
	}{
		"list run -p p1":                      {3, 450, "updated,asc", "2"},
		"list run -p p1 --limit 10":           {1, 10, "updated,desc", ""},
		"list run -p p1 --limit 10 --page 3":  {1, 10, "updated,desc", "3"},
		"list run -p p1 --limit 10 --page 99": {1, 0, "updated,desc", "99"},
	} {
		stub.Requests = nil
		out, err := dhcli(t, stub, strings.Fields(args)...)
		if err != nil {
			t.Errorf("%s: %v", args, err)
		}
		n, last := 0, corestub.Request{}
		for _, r := range stub.Requests {
			if r.Path == "/-/p1/runs" {
				n, last = n+1, r
			}
		}
		rows := strings.Count(out, "\n") - 1
		if n != want.requests || rows != want.rows || last.Query.Get("sort") != want.sort || last.Query.Get("page") != want.page {
			t.Errorf("%s: %d requests, %d rows, last %v; want %+v", args, n, rows, last.Query, want)
		}
	}
	for args, want := range map[string]string{
		"list run -p p1 --page 1": "only with --limit", "list run -p p1 --limit -1": "negative", "list run -p p1 --limit 9999": "can not be more than",
	} {
		if _, err := dhcli(t, stub, strings.Fields(args)...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", args, err, want)
		}
	}
}

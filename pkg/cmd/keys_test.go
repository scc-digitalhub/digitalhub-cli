// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"net/http"
	"strings"
	"testing"

	"dhcli/internal/corestub"
)

const (
	functionKey = "store://p1/function/python/f:id1"
	runKey      = "store://p1/run/python+job:run/r:id2"
)

// keysStub is a Core with a function, MyFn, of which keys have the name in lower case, and a run
// of it.
func keysStub(t *testing.T) *corestub.Server {
	stub := corestub.New(t)
	stub.Seed("/-/p1/functions", map[string]any{"name": "MyFn", "kind": "python"})
	stub.Seed("/-/p1/runs", map[string]any{"name": "r", "kind": "python+job:run", "spec": map[string]any{"function": "python://p1/MyFn:id1"}})
	stub.Seed("/-/p1/functions", map[string]any{"name": "g", "kind": "python"})
	stub.Handle("GET", "/-/p1/functions/id1/extensions", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("[]")) })
	return stub
}

func TestCommandsTakeKeys(t *testing.T) {
	for _, c := range []struct {
		args string
		// want is the last request, and its filter by function.
		want, function string
	}{
		{"get function " + functionKey, "GET /-/p1/functions/id1", ""},
		{"get function " + functionKey + " -p p1", "GET /-/p1/functions/id1", ""},
		{"get function store://p1/function/python/g", "GET /-/p1/functions", ""},
		{"get run store://p1/run/python+job:run/id2", "GET /-/p1/runs/id2", ""},
		{"stop " + runKey, "POST /-/p1/runs/id2/stop", ""},
		{"run job -i " + functionKey, "POST /-/p1/runs", ""},
		{"run job -i store://p1/function/python/g", "POST /-/p1/runs", ""},
		{"list extension function " + functionKey, "GET /-/p1/functions/id1/extensions", ""},
		{"list run --function " + functionKey, "GET /-/p1/runs", "python://p1/MyFn:id1"},
		{"list trigger --function " + functionKey, "GET /-/p1/triggers", "python://p1/MyFn:id1"},
		{"list run --function store://p1/function/python/g", "GET /-/p1/runs", "python://p1/g"},
		{"list run --function python://p1/MyFn:id1 -p p1", "GET /-/p1/runs", "python://p1/MyFn:id1"},
	} {
		stub := keysStub(t)
		if _, err := dhcli(t, stub, strings.Fields(c.args)...); err != nil {
			t.Errorf("%s: %v", c.args, err)
			continue
		}
		last := stub.Requests[len(stub.Requests)-1]
		if got := last.Method + " " + last.Path; got != c.want || last.Query.Get("function") != c.function {
			t.Errorf("%s: %s, function %q; want %s, %q", c.args, got, last.Query.Get("function"), c.want, c.function)
		}
	}
}

func TestCommandsRefuseOtherKeys(t *testing.T) {
	for args, want := range map[string]string{
		"get function " + runKey:                               "not of a run",
		"get function " + functionKey + " -p p2":               "in project p1",
		"list run --function " + functionKey + " -p p2":        "not in project p2",
		"list run --function " + runKey:                        "is the key of a run",
		"list run --function store://p1/function/python/myfn":  "names in lower case",
		"list trigger --function store://p1/function/python/g": "must have an id",
		"delete trigger store://p1/trigger/scheduler/t -y":     "with an id",
		"run job -i " + runKey:                                 "not of a run",
		"get function store://p1/function":                     "invalid key",
	} {
		stub := keysStub(t)
		if _, err := dhcli(t, stub, strings.Fields(args)...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", args, err, want)
		}
	}
}

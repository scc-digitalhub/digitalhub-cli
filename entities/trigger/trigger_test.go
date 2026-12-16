// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package trigger_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"dhcli/entities/trigger"
	del "dhcli/handlers/delete"
	"dhcli/handlers/run"
	"dhcli/handlers/stop"
	"dhcli/internal/corestub"
)

const base = "/-/p1/triggers"

func TestRunAndStopByName(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed(base, map[string]any{"name": "t", "kind": "scheduler"})
	stub.Seed(base, map[string]any{"name": "t", "kind": "scheduler"})

	var out bytes.Buffer
	if err := trigger.Run(context.Background(), env, &out, "", run.Options{Project: "p1", Name: "t"}); err != nil {
		t.Fatal(err)
	}
	if p := stub.Last("POST").Path; p != base+"/id2/run" {
		t.Errorf("posted to %s", p)
	}
	if !strings.Contains(out.String(), "started, state RUNNING") {
		t.Errorf("output %q", out.String())
	}

	out.Reset()
	if err := trigger.Stop(context.Background(), env, &out, "id1", stop.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	if p := stub.Last("POST").Path; p != base+"/id1/stop" {
		t.Errorf("posted to %s", p)
	}
	if !strings.Contains(out.String(), "trigger t (id1): stopped, state STOPPED") {
		t.Errorf("output %q", out.String())
	}
}

// TestDeleteByNameIsRefused checks that no request is sent: Core does not delete triggers by name.
func TestDeleteByNameIsRefused(t *testing.T) {
	stub, env := corestub.Env(t)
	stub.Seed(base, map[string]any{"name": "t", "kind": "scheduler"})
	err := trigger.Delete(context.Background(), env, nil, &bytes.Buffer{}, "", del.Options{Project: "p1", Name: "t", Yes: true})
	if err == nil || !strings.Contains(err.Error(), "by id only") || len(stub.Requests) != 0 {
		t.Errorf("error %v, requests %v", err, stub.Requests)
	}
}

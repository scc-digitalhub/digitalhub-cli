// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project_test

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	"dhcli/entities/project"
	"dhcli/entities/run"
	"dhcli/handlers/metrics"
	"dhcli/internal/corestub"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

func TestMetricsRoutes(t *testing.T) {
	stub, env := corestub.Env(t)
	body := []byte(`{"metrics":[{"name":"cpu","unit":"m","summary":[{"name":"avg","value":100}]}]}`)
	for _, p := range []string{"/resource_metrics", "/projects/p1/resource_metrics", "/-/p1/runs/r1/resource_metrics"} {
		stub.Handle("GET", p, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) })
	}
	ctx := context.Background()

	var out bytes.Buffer
	if err := project.Metrics(ctx, env, &out, "p1", metrics.Options{}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Project: p1\n\ncpu : avg=100m\n" {
		t.Errorf("project: %q", out.String())
	}
	out.Reset()
	if err := run.Metrics(ctx, env, &out, "r1", metrics.Options{Project: "p1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "Run: r1  Project: p1") {
		t.Errorf("run: %q", out.String())
	}
	out.Reset()
	if err := metrics.Run(ctx, &out, resourcemetrics.New(env.Core(), ""), "Instance: x", "", metrics.Options{Output: "json"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"name": "cpu"`) {
		t.Errorf("instance: %q", out.String())
	}
}

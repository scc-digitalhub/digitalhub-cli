// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"bytes"
	"testing"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

func TestFormat(t *testing.T) {
	for _, c := range []struct {
		name, unit string
		value      float64
		want       string
	}{
		{"cpu_usage", "", 0.25, "250m"},
		{"cpu_usage", "n", 1.5, "1.5"},
		{"cpu", "m", 2500, "2.5"},
		{"memory_usage", "", 1536, "1.5KiB"},
		{"disk", "B", 100, "100B"},
		{"mem", "MB", 2, "2MiB"},
		{"gpu", "percent", 42.9, "42%"},
		{"time", "seconds", 1.234, "1.23"},
		{"requests", "", 7.9, "7"},
	} {
		if got := Format(c.name, c.value, c.unit); got != c.want {
			t.Errorf("Format(%s, %v, %q) = %s, want %s", c.name, c.value, c.unit, got, c.want)
		}
	}
}

func TestShort(t *testing.T) {
	m := resourcemetrics.ResourceMetrics{Metrics: []resourcemetrics.Metrics{
		{Name: "cpu", Unit: "m", Summary: []resourcemetrics.Summary{{Name: "max", Value: 500}, {Name: "avg", Value: 200}}},
		{Name: "memory", Metrics: []resourcemetrics.Metric{{Timestamp: 1, Value: 1}, {Timestamp: 2, Value: 2048}}},
		{Name: "gpu"},
	}}
	var out bytes.Buffer
	if err := Short(&out, m); err != nil {
		t.Fatal(err)
	}
	want := "cpu    : avg=200m  max=500m\nmemory : last=2KiB\ngpu    : (no data)\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

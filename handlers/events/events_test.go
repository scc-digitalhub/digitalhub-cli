// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"testing"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

func TestDestination(t *testing.T) {
	cases := []struct{ project, resource, id, want string }{
		{"p1", "runs", "", "/notifications/p1/runs"},
		{"p1", "runs", "abc", "/notifications/p1/runs/abc"},
		{"p1", "projects", "p1", "/notifications/p1/projects/p1"},
	}
	for _, c := range cases {
		if got := Destination(c.project, c.resource, c.id); got != c.want {
			t.Errorf("Destination(%q, %q, %q) = %q, want %q", c.project, c.resource, c.id, got, c.want)
		}
	}
}

func TestRunRequiresProject(t *testing.T) {
	err := Run[models.Base](t.Context(), nil, nil, nil, "runs", "", Options{})
	if err == nil {
		t.Fatal("Run without a project: want an error")
	}
}

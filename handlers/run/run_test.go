// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"
	"regexp"
	"testing"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

type fn struct{ models.Base }

type getter struct{}

func (getter) Get(_ context.Context, id string) (fn, error) {
	return fn{models.Base{ID: id, Name: "f", Kind: "python", Project: "p1"}}, nil
}

type creator struct{ sent []fn }

func (c *creator) Create(_ context.Context, r fn) (fn, error) {
	c.sent = append(c.sent, r)
	return r, nil
}

func TestExecuteNamesRunsWithoutAName(t *testing.T) {
	var runs creator
	if _, err := Execute[fn, fn](context.Background(), io.Discard, getter{}, &runs, "function", "id1", Options{Task: "job"}); err != nil {
		t.Fatal(err)
	}
	if runs.sent[0].ID != runs.sent[0].Name {
		t.Errorf("id %q, name %q: want the same, so that Core picks the name", runs.sent[0].ID, runs.sent[0].Name)
	}
	if name := runs.sent[0].Name; !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(name) {
		t.Errorf("name = %q, want a generated id: Core rejects an empty name", name)
	}
	def := map[string]any{"name": "mine", "spec": map[string]any{"parameters": map[string]any{"x": 1}}}
	if _, err := Execute[fn, fn](context.Background(), io.Discard, getter{}, &runs, "function", "id1", Options{Task: "job", Object: def}); err != nil {
		t.Fatal(err)
	}
	if runs.sent[1].Name != "mine" {
		t.Errorf("name = %q, want the one given", runs.sent[1].Name)
	}
	if _, set := def["spec"].(map[string]any)["task"]; set {
		t.Error("Execute changed the object given")
	}
}

type clashing struct{ n int }

func (c *clashing) Create(_ context.Context, r fn) (fn, error) {
	c.n++
	if c.n < 3 {
		return fn{}, &core.Error{Status: 400, Message: "name already exists with different kind"}
	}
	return r, nil
}

func TestExecuteAsksForAnotherName(t *testing.T) {
	var runs clashing
	if _, err := Execute[fn, fn](context.Background(), io.Discard, getter{}, &runs, "function", "id1", Options{Task: "job"}); err != nil || runs.n != 3 {
		t.Errorf("tries %d, %v", runs.n, err)
	}
	runs = clashing{}
	if _, err := Execute[fn, fn](context.Background(), io.Discard, getter{}, &runs, "function", "id1", Options{Task: "job", Object: map[string]any{"name": "mine"}}); err == nil || runs.n != 1 {
		t.Errorf("a name the user gave is not changed: tries %d, %v", runs.n, err)
	}
}

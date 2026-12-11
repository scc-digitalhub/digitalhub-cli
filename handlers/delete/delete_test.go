// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package delete_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	del "dhcli/handlers/delete"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

type dto struct {
	models.Base
	models.Status `json:"status,omitempty"`
}

// fake is a Core that deletes in the background: each Get of an id returns the next of its
// states, the last one again and again; "" (or no states) is a 404, the entity is gone.
type fake struct {
	states   map[string][]string
	messages map[string]string
	deleted  []string
	gets     int
}

func (f *fake) Delete(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func (f *fake) Get(_ context.Context, id string) (dto, error) {
	f.gets++
	seq := f.states[id]
	if len(seq) == 0 || seq[0] == "" {
		return dto{}, &core.Error{Status: http.StatusNotFound}
	}
	if len(seq) > 1 {
		f.states[id] = seq[1:]
	}
	status := models.Status{"state": seq[0]}
	if m := f.messages[id]; m != "" {
		status["message"] = m
	}
	return dto{Base: models.Base{ID: id, Name: "a"}, Status: status}, nil
}

// versioned adds deleting by name: every id in versions has the name.
type versioned struct {
	*fake
	versions     map[string][]string
	deletedNames []string
}

func (v *versioned) DeleteAll(_ context.Context, name string) error {
	v.deletedNames = append(v.deletedNames, name)
	return nil
}

func (v *versioned) FindAll(_ context.Context, name string) ([]dto, error) {
	var out []dto
	for _, id := range v.versions[name] {
		out = append(out, dto{Base: models.Base{ID: id, Name: name}})
	}
	return out, nil
}

func run(t *testing.T, ctx context.Context, svc del.Service[dto], id string, o del.Options) (string, error) {
	t.Helper()
	o.Yes = true
	if o.Interval == 0 {
		o.Interval = time.Millisecond
	}
	var out bytes.Buffer
	err := del.Run(ctx, nil, &out, svc, "artifact", id, o)
	return out.String(), err
}

func TestDeletedAtOnce(t *testing.T) {
	f := &fake{}
	out, err := run(t, context.Background(), f, "id1", del.Options{})
	if err != nil || out != "Deleted artifact id1.\n" || len(f.deleted) != 1 {
		t.Errorf("%v %q %v", err, out, f.deleted)
	}
}

func TestBackgroundByDefault(t *testing.T) {
	f := &fake{states: map[string][]string{"id1": {"DELETING", ""}}}
	out, err := run(t, context.Background(), f, "id1", del.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Deletion of artifact id1 started, state DELETING") || !strings.Contains(out, "--wait") {
		t.Errorf("output %q", out)
	}
	if f.gets != 1 {
		t.Errorf("without --wait the state is read once, got %d reads", f.gets)
	}
}

func TestWaitUntilGone(t *testing.T) {
	f := &fake{states: map[string][]string{"id1": {"DELETING", "DELETING", ""}}}
	out, err := run(t, context.Background(), f, "id1", del.Options{Wait: true})
	if err != nil || out != "Deleted artifact id1.\n" || f.gets != 3 {
		t.Errorf("%v %q, %d reads", err, out, f.gets)
	}
}

func TestWaitEndsInError(t *testing.T) {
	f := &fake{
		states:   map[string][]string{"id1": {"DELETING", "ERROR"}},
		messages: map[string]string{"id1": "children left"},
	}
	_, err := run(t, context.Background(), f, "id1", del.Options{Wait: true})
	if err == nil || !strings.Contains(err.Error(), "a (id1) failed: children left") || !strings.Contains(err.Error(), "delete it again") {
		t.Errorf("error %v", err)
	}
}

func TestErrorWithoutWait(t *testing.T) {
	f := &fake{states: map[string][]string{"id1": {"ERROR"}}}
	if _, err := run(t, context.Background(), f, "id1", del.Options{}); err == nil || !strings.Contains(err.Error(), "failed: state ERROR") {
		t.Errorf("error %v", err)
	}
}

func TestWaitTimeout(t *testing.T) {
	f := &fake{states: map[string][]string{"id1": {"DELETING"}}}
	_, err := run(t, context.Background(), f, "id1", del.Options{Wait: true, Timeout: 30 * time.Millisecond, Interval: 5 * time.Millisecond})
	if err == nil || !strings.Contains(err.Error(), "not completed after 30ms: a (id1) still DELETING") {
		t.Errorf("error %v", err)
	}
}

func TestWaitInterrupted(t *testing.T) {
	f := &fake{states: map[string][]string{"id1": {"DELETING"}}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := run(t, ctx, f, "id1", del.Options{Wait: true}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v", err)
	}
}

func TestTimeoutNeedsWait(t *testing.T) {
	f := &fake{}
	if _, err := run(t, context.Background(), f, "id1", del.Options{Timeout: time.Minute}); err == nil || !strings.Contains(err.Error(), "--timeout needs --wait") {
		t.Errorf("error %v", err)
	}
	if len(f.deleted) != 0 {
		t.Errorf("deleted %v", f.deleted)
	}
}

func TestWaitEveryVersion(t *testing.T) {
	v := &versioned{
		fake:     &fake{states: map[string][]string{"v1": {""}, "v2": {"DELETING", "DELETING", ""}}},
		versions: map[string][]string{"a": {"v1", "v2"}},
	}
	out, err := run(t, context.Background(), v, "", del.Options{Name: "a"})
	if err != nil || !strings.Contains(out, "Deletion of every version of artifact a started, state DELETING") {
		t.Errorf("without --wait: %v %q", err, out)
	}

	v.states["v2"] = []string{"DELETING", ""}
	out, err = run(t, context.Background(), v, "", del.Options{Name: "a", Wait: true})
	if err != nil || out != "Deleted every version of artifact a.\n" || len(v.deletedNames) != 2 {
		t.Errorf("with --wait: %v %q %v", err, out, v.deletedNames)
	}
}

func TestNameNeedsVersions(t *testing.T) {
	if _, err := run(t, context.Background(), &fake{}, "", del.Options{Name: "a"}); err == nil || !strings.Contains(err.Error(), "by id only") {
		t.Errorf("error %v", err)
	}
}

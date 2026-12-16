// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package log

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/logs"
)

// reads returns each content in turn, the last one forever, and cancels when it is reached.
type reads struct {
	contents []string
	n        int
	cancel   func()
}

func (r *reads) List(context.Context, string) ([]logs.Log, error) {
	c := r.contents[min(r.n, len(r.contents)-1)]
	r.n++
	if r.n >= len(r.contents) {
		r.cancel()
	}
	return []logs.Log{
		{ID: "l1", Extensions: map[string]any{"container": "main"}, Content: []byte(c)},
		{ID: "l2", Extensions: map[string]any{"container": "sidecar"}, Content: []byte("side\n")},
	}, nil
}

func TestFollowPrintsOnlyWhatIsNew(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	line := func(s string) string { return strings.Repeat(s, 40) + "\n" }
	a, b, c, d, e := line("a"), line("b"), line("c"), line("d"), line("e")
	// grows; then the start drops out; then it is the same; then it repeats a line
	r := &reads{contents: []string{a + b, a + b + c, b + c + d, b + c + d, c + d + d + e}, cancel: cancel}
	var out, errw bytes.Buffer
	if err := Run(ctx, &out, &errw, r, "run", "id1", Options{Follow: true, Interval: time.Millisecond}); err != nil {
		t.Fatal(err)
	}
	if want := a + b + c + d + d + e; out.String() != want {
		t.Errorf("printed %q, want %q", out.String(), want)
	}
	if !strings.Contains(errw.String(), "main, sidecar") {
		t.Errorf("notice %q", errw.String())
	}
}

func TestContainer(t *testing.T) {
	r := &reads{contents: []string{"main\n"}, cancel: func() {}}
	var out bytes.Buffer
	if err := Run(context.Background(), &out, &bytes.Buffer{}, r, "run", "id1", Options{Container: "sidecar"}); err != nil || out.String() != "side\n" {
		t.Errorf("%v %q", err, out.String())
	}
	err := Run(context.Background(), &out, &bytes.Buffer{}, r, "run", "id1", Options{Container: "nope"})
	if err == nil || !strings.Contains(err.Error(), "main, sidecar") {
		t.Errorf("unknown container: %v", err)
	}
}

func TestUnseen(t *testing.T) {
	long := strings.Repeat("ab", 50)
	for _, c := range []struct{ last, content, want string }{
		{"", "x", "x"},
		{long, long + "new", "new"},
		{"zz" + long, long + "new", "new"},
		{long, long, ""},
		{long, "restarted", "restarted"},
		{"short", "short and more", " and more"},
		{"aaaa", "aaaab", "b"},
	} {
		if got := unseen(c.last, c.content); got != c.want {
			t.Errorf("unseen(%q, %q) = %q, want %q", c.last, c.content, got, c.want)
		}
	}
}

// TestPick checks the log printed by default: the container running the function's code, and of a
// container started again the last attempt.
func TestPick(t *testing.T) {
	l := func(container, content string) logs.Log {
		return logs.Log{ID: content, Extensions: map[string]any{"container": container}, Content: []byte(content)}
	}
	list := []logs.Log{l("init-container-r1", "init"), l("c-pythonjob-r1", "first"), l("sidecar", "side"), l("c-pythonjob-r1", "last")}
	for container, want := range map[string]string{"": "last", "c-pythonjob-r1": "last", "init-container-r1": "init"} {
		got, err := Pick(list, container, "run", "r1")
		if err != nil || string(got.Content) != want {
			t.Errorf("%q: %s, %v; want %s", container, got.Content, err, want)
		}
	}
	if got, err := Pick(list, "", "run", "r2"); err != nil || string(got.Content) != "init" {
		t.Errorf("no container of the run: %s, %v; want the first", got.Content, err)
	}
	if _, err := Pick(list, "x", "run", "r1"); err == nil || strings.Count(err.Error(), "c-pythonjob-r1") != 1 {
		t.Errorf("unknown container: %v, want the containers named once", err)
	}
	if _, err := Pick(nil, "", "run", "r1"); err == nil {
		t.Error("no logs: want an error")
	}
}

func TestTail(t *testing.T) {
	for _, c := range []struct {
		content string
		n       int
		want    string
	}{
		{"a\nb\nc\n", 2, "b\nc\n"}, {"a\nb\nc", 2, "b\nc"}, {"a\nb\n", 2, "a\nb\n"}, {"a\nb\n", 9, "a\nb\n"},
		{"a\n\n", 1, "\n"}, {"", 3, ""}, {"a\nb\n", 0, ""},
	} {
		if got := Tail(c.content, c.n); got != c.want {
			t.Errorf("last %d of %q: %q, want %q", c.n, c.content, got, c.want)
		}
	}
}

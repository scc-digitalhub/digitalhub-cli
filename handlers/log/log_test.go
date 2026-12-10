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

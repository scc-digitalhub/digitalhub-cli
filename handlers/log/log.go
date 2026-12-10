// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package log is what `dhcli log <entity>` does for any entity with logs (runs): print the log
// of one of its containers, once or following it.
package log

import (
	"context"
	"fmt"
	"io"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/logs"
)

// DefaultInterval is how often a followed log is read again.
const DefaultInterval = 5 * time.Second

// minOverlap is the shortest overlap between two reads taken as the same log: a shorter one is a
// coincidence, and the log restarted.
const minOverlap = 64

// Options are the flags every log command takes.
type Options struct {
	Project string
	// Container selects the log by container name; by default the first one.
	Container string
	// Follow reads the log again every Interval, printing what is new, until interrupted.
	Follow   bool
	Interval time.Duration
}

// Lister lists logs: a logs service.
type Lister interface {
	List(ctx context.Context, id string) ([]logs.Log, error)
}

// Run prints the log of the entity with id on w; notices go to errw.
func Run(ctx context.Context, w, errw io.Writer, svc Lister, what, id string, o Options) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	interval := o.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}

	var last string
	for first := true; ; first = false {
		list, err := svc.List(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		l, err := pick(list, o.Container, what, id)
		if err != nil {
			return err
		}
		if first && o.Container == "" && len(list) > 1 {
			fmt.Fprintf(errw, "%d containers: %s; printing %s, use -c to choose\n", len(list), strings.Join(names(list), ", "), Name(l))
		}

		content := string(l.Content)
		if _, err := io.WriteString(w, unseen(last, content)); err != nil {
			return err
		}
		last = content

		if !o.Follow {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}
}

// unseen returns the part of content not in last, the content printed before. Core keeps a
// bounded tail of each log: a read is the previous one, less what dropped out at its start, plus
// what is new. So what follows the longest suffix of last that content starts with is new; all
// of content when that overlap is too short to be the same log.
func unseen(last, content string) string {
	k := overlap(last, content)
	if k < min(len(last), len(content), minOverlap) {
		return content
	}
	return content[k:]
}

// overlap returns the length of the longest suffix of a that is a prefix of b (KMP).
func overlap(a, b string) int {
	n := min(len(a), len(b))
	if n == 0 {
		return 0
	}
	p, t := b[:n], a[len(a)-n:]
	fail := make([]int, n)
	for i, k := 1, 0; i < n; i++ {
		for k > 0 && p[i] != p[k] {
			k = fail[k-1]
		}
		if p[i] == p[k] {
			k++
		}
		fail[i] = k
	}
	k := 0
	for i := 0; i < len(t); i++ {
		for k > 0 && (k == n || t[i] != p[k]) {
			k = fail[k-1]
		}
		if t[i] == p[k] {
			k++
		}
	}
	return k
}

// Name names the log: its container, or its pod, or its id.
func Name(l logs.Log) string {
	for _, k := range []string{"container", "pod"} {
		if v, _ := l.Extensions[k].(string); v != "" {
			return v
		}
	}
	return l.ID
}

func names(list []logs.Log) []string {
	var out []string
	for _, l := range list {
		out = append(out, Name(l))
	}
	return out
}

// pick returns the log of container, or the first one.
func pick(list []logs.Log, container, what, id string) (logs.Log, error) {
	if len(list) == 0 {
		return logs.Log{}, fmt.Errorf("%s %s has no logs yet", what, id)
	}
	if container == "" {
		return list[0], nil
	}
	i := slices.IndexFunc(list, func(l logs.Log) bool { return Name(l) == container })
	if i < 0 {
		return logs.Log{}, fmt.Errorf("%s %s has no log for container %q: the containers are %s", what, id, container, strings.Join(names(list), ", "))
	}
	return list[i], nil
}

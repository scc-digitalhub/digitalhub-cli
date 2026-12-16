// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"dhcli/handlers/get"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Final are the states a run does not leave by itself. Core defines them only for what it runs on
// Kubernetes (K8sRunnable), not for runs.
var Final = []models.State{models.StateCompleted, models.StateError, models.StateStopped, models.StateDeleted}

// How often Wait reads the run: seldom when Core notifies its changes, as a safety net.
const (
	DefaultInterval  = 5 * time.Second
	notifiedInterval = 15 * time.Second
)

// DefaultPatience is how long reads may fail, once the run was read, before Wait gives up: enough
// for Core to restart.
const DefaultPatience = 2 * time.Minute

// Waiting are the options of Wait.
type Waiting struct {
	// Timeout limits the wait; 0 waits until ctx is done.
	Timeout time.Duration
	// Interval is how often the run is read when Core does not notify its changes; 0 is
	// DefaultInterval.
	Interval time.Duration
	// Patience is how long Core may not answer, or fail, before giving up; 0 is DefaultPatience.
	Patience time.Duration
	// Watch, when set, calls changed once it receives Core's notifications about the run, and then
	// on every one, until ctx is done. When it fails, the run is read every Interval.
	Watch func(ctx context.Context, changed func()) error
	// Progress, when set, is called with every new state of the run.
	Progress func(state models.State, message string)
}

// Ended is how a wait ended.
type Ended[D any] struct {
	// Last is the run as last read.
	Last D
	// State is its state, DELETED when the run no longer exists.
	State models.State
	// Done is false when the wait timed out.
	Done bool
}

// Wait waits until the run with id is done: in a Final state or, when it serves, up (see Up).
// A timeout is not an error: the run is returned as it is, not Done.
func Wait[D models.WithBase](ctx context.Context, svc get.Getter[D], id string, o Waiting) (Ended[D], error) {
	parent := ctx
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if o.Timeout > 0 {
		var expire context.CancelFunc
		ctx, expire = context.WithTimeout(ctx, o.Timeout)
		defer expire()
	}
	interval := o.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}

	wake := make(chan struct{}, 1)
	var notified atomic.Bool
	if o.Watch != nil {
		go func() {
			_ = o.Watch(ctx, func() {
				notified.Store(true)
				select {
				case wake <- struct{}{}:
				default: // a read is already due
				}
			})
			notified.Store(false)
		}()
	}

	var end Ended[D]
	patience := o.Patience
	if patience <= 0 {
		patience = DefaultPatience
	}
	var failing time.Time // since when
	for read := false; ; {
		d, err := svc.Get(ctx, id)
		switch {
		case err == nil:
			read, failing = true, time.Time{}
			if s := models.State(output.State(d)); s != end.State {
				end.State = s
				if o.Progress != nil {
					o.Progress(s, Message(d))
				}
			}
			end.Last = d
			if slices.Contains(Final, end.State) || Up(d) {
				end.Done = true
				return end, nil
			}
		case read && core.IsNotFound(err):
			end.State, end.Done = models.StateDeleted, true
			return end, nil
		case ctx.Err() != nil && read:
			// the wait is over: see below
		case read && transient(err) && (failing.IsZero() || time.Since(failing) < patience):
			if failing.IsZero() {
				failing = time.Now()
			}
		case read:
			return end, fmt.Errorf("could not read run %s any more, it goes on, state %s: %w", id, end.State, err)
		default:
			return end, fmt.Errorf("could not read run %s: %w", id, err)
		}

		every := interval
		if notified.Load() {
			every = max(every, notifiedInterval)
		}
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) && parent.Err() == nil {
				return end, nil
			}
			return end, parent.Err()
		case <-wake:
		case <-time.After(every):
		}
	}
}

// transient reports whether a read that failed may work again: Core was not reached, or failed.
func transient(err error) bool {
	status := core.StatusCode(err)
	return status == 0 || status >= 500 || status == http.StatusTooManyRequests
}

// Up reports whether a run that keeps running is up: RUNNING, and with its service published
// (status.service) when it serves. It is false for a run that ends by itself.
func Up(d models.WithBase) bool {
	if output.State(d) != string(models.StateRunning) {
		return false
	}
	switch TaskAction(d.GetKind()) {
	case "serve":
		return statusField(d, "service") != nil
	case "deploy":
		return true
	}
	return false
}

// TaskAction returns the action of a task or a run from its kind: serve for python+serve and
// python+serve:run.
func TaskAction(kind string) string {
	_, action, _ := strings.Cut(kind, "+")
	action, _, _ = strings.Cut(action, ":")
	return action
}

// Message returns status.message, or "".
func Message(d any) string {
	m, _ := statusField(d, "message").(string)
	return m
}

func statusField(d any, name string) any {
	if s, ok := d.(models.WithStatus); ok {
		return s.GetStatus()[name]
	}
	return nil
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package delete is what `dhcli delete <entity>` does for any entity: delete one by id, or
// every version with a name, after confirmation.
//
// Core deletes in the background: an entity with a lifecycle moves to DELETING, its finalizers
// remove what it owns (children, files, logs, metrics), then it is removed, or it moves to ERROR
// when that fails. Like kubectl, the command waits for the outcome by default (--wait, limited by
// --timeout); with --wait=false it returns once the deletion has started.
package delete

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"dhcli/input"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// DefaultInterval is how often Wait checks whether the deletion is over.
const DefaultInterval = 2 * time.Second

// Options are the flags every delete command takes.
type Options struct {
	Project string
	// Name deletes every version with that name, instead of an id.
	Name string
	// Yes skips the confirmation.
	Yes bool
	// Wait waits until Core has removed what was deleted, or failed to. The commands set it by
	// default; without it Run returns once the deletion has started.
	Wait bool
	// Timeout limits Wait; 0 waits until interrupted.
	Timeout time.Duration
	// Interval is how often Wait checks; 0 is DefaultInterval.
	Interval time.Duration
	// Output is the format of the Result printed; JSON and YAML print nothing else.
	Output string
}

// Result is the outcome of a deletion.
type Result struct {
	// IDs are the ids of what was deleted: every version with --name.
	IDs []string `json:"ids"`
	// Completed is false when Core is still deleting, in the background: without Wait.
	Completed bool `json:"completed"`
	// State is the state of what Core is still deleting.
	State string `json:"state,omitempty"`
}

// Service deletes and reads DTOs by id: an entity service.
type Service[D any] interface {
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (D, error)
}

// NameService deletes and finds every version with a name: a versionable entity service.
type NameService[D any] interface {
	DeleteAll(ctx context.Context, name string) error
	FindAll(ctx context.Context, name string) ([]D, error)
}

// Run deletes the DTO with id, or every version named o.Name, asking on w and reading from r
// first unless o.Yes; what names the entity in messages. Then it reports whether Core is done,
// waiting for it with o.Wait.
func Run[D models.WithBase](ctx context.Context, r io.Reader, w io.Writer, svc Service[D], what, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	t, err := targetOf(ctx, svc, what, id, o)
	if err != nil {
		return err
	}
	notices := w
	if f != output.Short {
		if !o.Yes {
			return errors.New("--out json and yaml print only the result: confirm with --yes")
		}
		notices = io.Discard
	}
	if o.Timeout < 0 {
		return errors.New("--timeout can not be negative")
	}
	if o.Timeout > 0 && !o.Wait {
		return errors.New("--timeout applies only when waiting: remove --wait=false")
	}

	if !o.Yes {
		ok, err := input.Confirm(r, w, t.question)
		if err != nil {
			return err
		}
		if !ok {
			_, err := fmt.Fprintln(w, "Cancelled.")
			return err
		}
	}
	ids, err := t.del()
	if err != nil {
		return err
	}

	left, err := remaining(ctx, svc, ids)
	if err == nil && o.Wait && len(left) > 0 {
		if _, err := fmt.Fprintf(notices, "Waiting for Core to delete %s (Ctrl-C stops waiting, the deletion continues)...\n", t.name); err != nil {
			return err
		}
		left, err = wait(ctx, svc, left, o)
	}
	if err != nil {
		return err
	}
	res := Result{IDs: ids, Completed: len(left) == 0, State: states(left)}
	return output.Write(w, f, res, func(w io.Writer) error {
		if res.Completed {
			_, err := fmt.Fprintf(w, "Deleted %s.\n", t.name)
			return err
		}
		// only with --wait=false: Core is still at it
		_, err := fmt.Fprintf(w, "Deletion of %s started, state %s: Core completes it in the background.\n", t.name, res.State)
		return err
	})
}

// target is what a delete command deletes.
type target struct {
	question, name string
	// del deletes and returns the ids of the DTOs deleted.
	del func() ([]string, error)
}

func targetOf[D models.WithBase](ctx context.Context, svc Service[D], what, id string, o Options) (target, error) {
	switch {
	case id != "" && o.Name != "":
		return target{}, errors.New("use either an id or --name, not both")
	case id != "":
		return target{
			question: fmt.Sprintf("Delete %s %s?", what, id),
			name:     what + " " + id,
			del:      func() ([]string, error) { return []string{id}, svc.Delete(ctx, id) },
		}, nil
	case o.Name != "":
		n, ok := svc.(NameService[D])
		if !ok {
			return target{}, errors.New("this entity is deleted by id only")
		}
		return target{
			question: fmt.Sprintf("Delete every version of %s %s?", what, o.Name),
			name:     fmt.Sprintf("every version of %s %s", what, o.Name),
			del: func() ([]string, error) {
				// the ids to check afterwards: a version being deleted may not be searchable
				versions, err := n.FindAll(ctx, o.Name)
				if err != nil {
					return nil, err
				}
				ids := make([]string, 0, len(versions))
				for _, v := range versions {
					ids = append(ids, v.GetID())
				}
				return ids, n.DeleteAll(ctx, o.Name)
			},
		}, nil
	default:
		return target{}, errors.New("an id or --name is required")
	}
}

// remaining reads again the DTOs with ids, keeping the ones Core has not removed yet. A DTO in
// ERROR is an error: Core stopped deleting it.
func remaining[D models.WithBase](ctx context.Context, svc Service[D], ids []string) ([]D, error) {
	var left []D
	for _, id := range ids {
		d, err := svc.Get(ctx, id)
		if core.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if output.State(d) == string(models.StateError) {
			return nil, failed(d)
		}
		left = append(left, d)
	}
	return left, nil
}

// wait checks the DTOs left every o.Interval until Core has removed them all, fails one,
// o.Timeout expires or the user interrupts it. Neither of the last two stops the deletion.
func wait[D models.WithBase](ctx context.Context, svc Service[D], left []D, o Options) ([]D, error) {
	interval := o.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	parent := ctx
	if o.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, o.Timeout)
		defer cancel()
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for len(left) > 0 {
		select {
		case <-ctx.Done():
			return nil, stopped(parent, left, o)
		case <-ticker.C:
		}
		ids := make([]string, 0, len(left))
		for _, d := range left {
			ids = append(ids, d.GetID())
		}
		next, err := remaining(ctx, svc, ids)
		if err != nil {
			if ctx.Err() != nil {
				// interrupted or timed out during the check
				return nil, stopped(parent, left, o)
			}
			return nil, err
		}
		left = next
	}
	return nil, nil
}

// stopped is the error of a wait that ended before the deletion did: interrupted when parent
// is done, timed out otherwise.
func stopped[D models.WithBase](parent context.Context, left []D, o Options) error {
	if err := parent.Err(); err != nil {
		return fmt.Errorf("stopped waiting (%w): Core continues deleting %s, state %s", err, describe(left), states(left))
	}
	return fmt.Errorf("deletion not completed after %s: Core continues deleting %s, state %s", o.Timeout, describe(left), states(left))
}

// failed is the error of a DTO Core moved to ERROR while deleting it.
func failed(d models.WithBase) error {
	reason := "state ERROR"
	if s, ok := d.(models.WithStatus); ok {
		if m, _ := s.GetStatus()["message"].(string); m != "" {
			reason = m
		}
	}
	return fmt.Errorf("deleting %s failed: %s; delete it again to retry", describe([]models.WithBase{d}), reason)
}

// describe names DTOs as "<name> (<id>)", comma separated.
func describe[D models.WithBase](ds []D) string {
	names := make([]string, 0, len(ds))
	for _, d := range ds {
		names = append(names, fmt.Sprintf("%s (%s)", d.GetName(), d.GetID()))
	}
	return strings.Join(names, ", ")
}

// states returns the distinct states of ds, comma separated.
func states[D models.WithBase](ds []D) string {
	var out []string
	for _, d := range ds {
		s := output.State(d)
		if s == "" {
			s = "unknown"
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return strings.Join(out, ", ")
}

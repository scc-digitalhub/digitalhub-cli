// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package resume is what `dhcli resume <entity>` does for any entity with a lifecycle: perform
// its resume action and report the state it ends in.
package resume

import (
	"context"
	"errors"
	"io"

	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Action is the lifecycle action performed.
const Action = "resume"

// Options are the flags every resume command takes.
type Options struct {
	Project string
	Output  string
}

// Performer performs lifecycle actions: a lifecycle manager.
type Performer[D any] interface {
	Perform(ctx context.Context, id, action string) (D, error)
}

// Run resumes the entity with id and prints it.
func Run[D models.WithBase](ctx context.Context, w io.Writer, lc Performer[D], what, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("an id is required")
	}
	d, err := lc.Perform(ctx, id, Action)
	if err != nil {
		return err
	}
	return output.Write(w, f, d, func(w io.Writer) error { return output.Done(w, what, d, "resumed") })
}

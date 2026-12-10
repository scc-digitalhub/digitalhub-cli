// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package stop is what `dhcli stop <entity>` does for any entity with a lifecycle: perform its
// stop action and report the state it ends in.
package stop

import (
	"context"
	"io"

	"dhcli/handlers/get"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Action is the lifecycle action performed.
const Action = "stop"

// Options are the flags every stop command takes.
type Options struct {
	Project string
	// Name stops the latest version with that name, instead of an id.
	Name   string
	Output string
}

// Performer performs lifecycle actions: a lifecycle manager.
type Performer[D any] interface {
	Perform(ctx context.Context, id, action string) (D, error)
}

// Run stops the entity with id, or the latest version named o.Name, and prints it.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc get.Getter[D], lc Performer[D], what, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	if o.Name != "" || id == "" {
		d, err := get.Find(ctx, svc, id, o.Name)
		if err != nil {
			return err
		}
		id = d.GetID()
	}
	d, err := lc.Perform(ctx, id, Action)
	if err != nil {
		return err
	}
	return output.Write(w, f, d, func(w io.Writer) error { return output.Done(w, what, d, "stopped") })
}

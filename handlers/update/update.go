// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package update is what `dhcli update <entity>` does for any entity: replace it with the
// whole object of a file.
package update

import (
	"context"
	"errors"
	"fmt"
	"io"

	"dhcli/input"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Options are the flags every update command takes.
type Options struct {
	Project string
	// File holds the whole object: Core replaces the entity with it.
	File string
	// Object is the whole object itself, instead of File.
	Object map[string]any
	// Force also replaces a spec Core otherwise keeps; it requires the owner or an admin.
	Force  bool
	Output string
}

// Updater replaces DTOs: an entity service.
type Updater[D any] interface {
	Update(ctx context.Context, id string, dto D, force bool) (D, error)
}

// Build reads the DTO for id from the file: its id, when set, must be id; project is set when
// not empty.
func Build[D any](o Options, id string) (D, error) {
	var zero D
	m, err := input.Object(o.File, o.Object)
	if err != nil {
		return zero, err
	}
	if m == nil {
		return zero, errors.New("a file with the whole object is required: use -f")
	}
	if v, ok := m["id"]; ok && v != nil && v != id {
		return zero, fmt.Errorf("the file is for id %v, not %s", v, id)
	}
	m["id"] = id
	delete(m, "user")
	if o.Project != "" {
		m["project"] = o.Project
	}
	return input.Convert[D](m)
}

// Run replaces the DTO with id by dto and prints the result.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc Updater[D], what, id string, dto D, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	updated, err := svc.Update(ctx, id, dto, o.Force)
	if err != nil {
		return err
	}
	return output.Write(w, f, updated, func(w io.Writer) error {
		return output.Done(w, what, updated, "updated")
	})
}

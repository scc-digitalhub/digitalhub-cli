// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package get is what `dhcli get <entity>` does for any entity: find one by id, or the latest
// version by name, and print it, or print one of its extra data instead (see Extra).
package get

import (
	"context"
	"errors"
	"io"

	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Options are the flags every get command takes.
type Options struct {
	Project string
	// Name finds the latest version with that name, instead of an id.
	Name   string
	Output string
	// Extra prints this extra data of the entity instead of the entity; empty prints the entity.
	Extra Extra
}

// Getter reads DTOs by id: an entity service.
type Getter[D any] interface {
	Get(ctx context.Context, id string) (D, error)
}

// LatestGetter reads the latest version by name: a versionable entity service.
type LatestGetter[D any] interface {
	GetLatestByName(ctx context.Context, name string) (D, error)
}

// Find returns the DTO with id, or the latest version named name.
func Find[D any](ctx context.Context, svc Getter[D], id, name string) (D, error) {
	var zero D
	switch {
	case id != "" && name != "":
		return zero, errors.New("use either an id or --name, not both")
	case id != "":
		return svc.Get(ctx, id)
	case name != "":
		if l, ok := svc.(LatestGetter[D]); ok {
			return l.GetLatestByName(ctx, name)
		}
		return zero, errors.New("this entity is found by id only")
	default:
		return zero, errors.New("an id or --name is required")
	}
}

// Run finds the DTO and prints it.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc Getter[D], x Services, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	if o.Extra != "" && o.Extra != Labels && id != "" && o.Name == "" {
		// Core checks the entity exists, no need to read it first.
		return x.write(ctx, w, f, o.Extra, id)
	}
	d, err := Find(ctx, svc, id, o.Name)
	if err != nil {
		return err
	}
	if o.Extra == Labels {
		return writeLabels(w, f, d)
	}
	if o.Extra != "" {
		return x.write(ctx, w, f, o.Extra, d.GetID())
	}
	return output.Write(w, f, d, func(w io.Writer) error { return output.Describe(w, d) })
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package create is what `dhcli create <entity>` does for any entity: build the DTO from a file
// and the flags, create it, print the result.
package create

import (
	"context"
	"errors"
	"io"

	"dhcli/input"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Options are the flags every create command takes.
type Options struct {
	// Project is set in the DTO when not empty.
	Project string
	// File is a YAML or JSON definition; the flags below override its fields.
	File        string
	Name        string
	Kind        string
	Description string
	Labels      []string
	// ResetID removes the id of the file, so that Core assigns a new one.
	ResetID bool
	Output  string
}

// Creator creates DTOs: an entity service.
type Creator[D any] interface {
	Create(ctx context.Context, dto D) (D, error)
}

// Build returns the DTO defined by the options: the file, when set, then the flags. defaultKind
// is used when neither sets a kind; empty means a kind is required.
func Build[D any](o Options, defaultKind string) (D, error) {
	m := map[string]any{}
	if o.File != "" {
		var err error
		if m, err = input.ReadObject(o.File); err != nil {
			var zero D
			return zero, err
		}
	}
	if o.ResetID {
		delete(m, "id")
	}
	delete(m, "user")
	set := func(k, v string) {
		if v != "" {
			m[k] = v
		}
	}
	set("name", o.Name)
	set("kind", o.Kind)
	set("project", o.Project)
	if m["kind"] == nil || m["kind"] == "" {
		set("kind", defaultKind)
	}
	if o.Description != "" || len(o.Labels) > 0 {
		md, _ := m["metadata"].(map[string]any)
		if md == nil {
			md = map[string]any{}
		}
		if o.Description != "" {
			md["description"] = o.Description
		}
		if len(o.Labels) > 0 {
			md["labels"] = o.Labels
		}
		m["metadata"] = md
	}
	if s, _ := m["name"].(string); s == "" {
		var zero D
		return zero, errors.New("a name is required: use --name or a file with -f")
	}
	if s, _ := m["kind"].(string); s == "" {
		var zero D
		return zero, errors.New("a kind is required: use --kind or a file with -f")
	}
	return input.Convert[D](m)
}

// Run creates dto with svc and prints it; what names the entity in messages.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc Creator[D], what string, dto D, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	created, err := svc.Create(ctx, dto)
	if err != nil {
		return err
	}
	return output.Write(w, f, created, func(w io.Writer) error {
		return output.Done(w, what, created, "created")
	})
}

// Ready returns status with state READY, for data the platform stores in files (artifacts, data
// items, models) registered where it already is: Core creates the object CREATED and moves it to
// READY within the same call, or refuses the move.
func Ready(status models.Status) models.Status {
	if status == nil {
		status = models.Status{}
	}
	status["state"] = "READY"
	return status
}

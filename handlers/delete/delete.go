// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package delete is what `dhcli delete <entity>` does for any entity: delete one by id, or
// every version with a name, after confirmation.
package delete

import (
	"context"
	"errors"
	"fmt"
	"io"

	"dhcli/input"
)

// Options are the flags every delete command takes.
type Options struct {
	Project string
	// Name deletes every version with that name, instead of an id.
	Name string
	// Yes skips the confirmation.
	Yes bool
}

// Deleter deletes DTOs by id: an entity service.
type Deleter interface {
	Delete(ctx context.Context, id string) error
}

// NameDeleter deletes every version with a name: a versionable entity service.
type NameDeleter interface {
	DeleteAll(ctx context.Context, name string) error
}

// Run deletes the DTO with id, or every version named o.Name, asking on w and reading from r
// first unless o.Yes; what names the entity in messages.
func Run(ctx context.Context, r io.Reader, w io.Writer, svc Deleter, what, id string, o Options) error {
	var question string
	var del func() error
	switch {
	case id != "" && o.Name != "":
		return errors.New("use either an id or --name, not both")
	case id != "":
		question = fmt.Sprintf("Delete %s %s?", what, id)
		del = func() error { return svc.Delete(ctx, id) }
	case o.Name != "":
		n, ok := svc.(NameDeleter)
		if !ok {
			return errors.New("this entity is deleted by id only")
		}
		question = fmt.Sprintf("Delete every version of %s %s?", what, o.Name)
		del = func() error { return n.DeleteAll(ctx, o.Name) }
	default:
		return errors.New("an id or --name is required")
	}

	if !o.Yes {
		ok, err := input.Confirm(r, w, question)
		if err != nil {
			return err
		}
		if !ok {
			_, err := fmt.Fprintln(w, "Cancelled.")
			return err
		}
	}
	if err := del(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "Deleted %s %s.\n", what, firstOf(id, o.Name))
	return err
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

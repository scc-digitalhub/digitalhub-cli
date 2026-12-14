// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package schema is what `dhcli schema <entity> [kind]` does: list the kinds Core has a schema
// for, or print the schema of one kind, as rows of fields or as the JSON Schema itself.
package schema

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/schemas"
)

// Options are the flags of the schema command.
type Options struct {
	// Of keeps only the kinds declaring this parent, as <entity>:<kind>.
	Of     string
	Output string
}

// List prints the kinds of entity, sorted. JSON and YAML print Core's schemas, without uiSchema.
func List(ctx context.Context, w io.Writer, svc *schemas.Service, entity string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	items := []schemas.Schema{}
	// Core before the fix to its schema lists returns every kind on every page, with a total that
	// grows with the page number, so asking for the next page never ends: a page of 100 holds every
	// kind of an entity, and is the last one.
	page := core.Pageable{Size: 100}
	for {
		p, err := svc.List(ctx, entity, o.Of, page)
		if err != nil {
			return notFound(err, entity, "")
		}
		items = append(items, p.Content...)
		if !p.HasNext() || len(p.Content) == 0 {
			break
		}
		page = page.Next()
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Kind < items[j].Kind })
	for i := range items {
		items[i].UISchema = nil
	}
	return output.Write(w, f, items, func(w io.Writer) error {
		rows := make([][]string, 0, len(items))
		for _, s := range items {
			rows = append(rows, []string{s.Kind})
		}
		return output.Table(w, []string{"KIND"}, rows)
	})
}

// Get prints the schema of kind. The short format is a header (the schema, the prefix its fields
// live under, parents, title, description) and a row per field; JSON and YAML print the JSON
// Schema itself.
func Get(ctx context.Context, w io.Writer, svc *schemas.Service, entity, kind string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	s, err := svc.Get(ctx, entity, kind)
	if err != nil {
		return notFound(err, entity, kind)
	}
	return output.Write(w, f, s.Schema, func(w io.Writer) error {
		root, err := Decode(s.Schema)
		if err != nil {
			return err
		}
		parents := make([]string, 0, len(s.Of))
		for _, p := range s.Of {
			parents = append(parents, strings.ToLower(p.Entity)+":"+p.Kind)
		}
		header := [][2]string{
			{"Schema", strings.ToLower(s.Entity) + ":" + s.Kind},
			{"Prefix", Prefix(s.Entity)},
		}
		for _, p := range [][2]string{
			{"Parents", strings.Join(parents, ", ")},
			{"Title", root.Title},
			{"Description", root.Description},
		} {
			if p[1] != "" {
				header = append(header, p)
			}
		}
		if err := output.Fields(w, header...); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
		rows := [][]string{}
		for _, r := range Fields(root) {
			rows = append(rows, []string{r.Field, r.Type, r.Required, r.Default, r.Values, r.Title})
		}
		return output.Table(w, []string{"FIELD", "TYPE", "REQUIRED", "DEFAULT", "VALUES", "TITLE"}, rows)
	})
}

// Prefix is where the fields of a schema of entity live in an object: metadata and status have
// their own schemas (kinds metadata.base, status.python, ...), every other entity's kinds are
// specs.
func Prefix(entity string) string {
	switch e := strings.ToLower(entity); e {
	case "metadata", "status":
		return e
	default:
		return "spec"
	}
}

// notFound names what Core does not have, for a 404.
func notFound(err error, entity, kind string) error {
	if !core.IsNotFound(err) {
		return err
	}
	if kind == "" {
		return fmt.Errorf("Core has no schemas for %q", entity)
	}
	return fmt.Errorf("Core has no schema for %s kind %q", entity, kind)
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package list is what `dhcli list <entity>` does for any entity: search with the filters and
// print the results.
package list

import (
	"context"
	"io"
	"net/url"

	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Options are the flags every list command takes.
type Options struct {
	Project string
	// Name lists every version with that name; without it only the latest versions are listed.
	Name  string
	Kind  string
	State string
	// Filter holds the entity's own filter fields (Core's entity filters).
	Filter url.Values
	Output string
}

// Searcher searches every page: an entity service (for a versionable one, every version).
type Searcher[D any] interface {
	SearchAll(ctx context.Context, filter url.Values) ([]D, error)
}

// LatestSearcher searches the latest versions: a versionable entity service.
type LatestSearcher[D any] interface {
	SearchLatestAll(ctx context.Context, filter url.Values) ([]D, error)
}

// Find returns the DTOs matching the options, oldest update first.
func Find[D any](ctx context.Context, svc Searcher[D], o Options) ([]D, error) {
	q := url.Values{"size": {"200"}, "sort": {"updated,asc"}}
	for k, v := range o.Filter {
		for _, s := range v {
			if s != "" {
				q.Add(k, s)
			}
		}
	}
	for k, v := range map[string]string{"name": o.Name, "kind": o.Kind, "state": o.State} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if l, ok := svc.(LatestSearcher[D]); ok && o.Name == "" {
		return l.SearchLatestAll(ctx, q)
	}
	return svc.SearchAll(ctx, q)
}

// Run finds the DTOs and prints them, as a table of output.Row in the short format.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc Searcher[D], o Options) error {
	return RunTable(ctx, w, svc, o, output.ListHeader, func(d D) []string { return output.Row(d) })
}

// RunTable is Run with the entity's own columns.
func RunTable[D any](ctx context.Context, w io.Writer, svc Searcher[D], o Options, header []string, row func(D) []string) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	items, err := Find(ctx, svc, o)
	if err != nil {
		return err
	}
	if items == nil {
		items = []D{}
	}
	return output.Write(w, f, items, func(w io.Writer) error {
		rows := make([][]string, 0, len(items))
		for _, d := range items {
			rows = append(rows, row(d))
		}
		return output.Table(w, header, rows)
	})
}

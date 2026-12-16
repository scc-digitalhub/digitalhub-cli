// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package list is what `dhcli list <entity>` does for any entity: search with the filters and
// print the results.
package list

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"time"

	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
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
	// Limit, when not 0, keeps only the entities updated last, as many as Limit, the last first.
	Limit int
	// Skip skips as many times Limit entities: the next page is Skip 1.
	Skip int
	// Page, when set, reads that page only, the last updated first; Find completes it.
	Page   *Page
	Output string
}

// maxPageSize is the size Core cuts a page to.
const maxPageSize = 2000

// Page is a page of results.
type Page struct {
	// Number is the 0-based number of the page, and Size its size.
	Number, Size int
	// Total is how many entities match, on every page. Set by Find.
	Total int64
}

// Searcher searches every page: an entity service (for a versionable one, every version).
type Searcher[D any] interface {
	SearchAll(ctx context.Context, filter url.Values) ([]D, error)
}

// LatestSearcher searches the latest versions: a versionable entity service.
type LatestSearcher[D any] interface {
	SearchLatestAll(ctx context.Context, filter url.Values) ([]D, error)
}

// Pager searches one page: an entity service (for a versionable one, every version).
type Pager[D any] interface {
	Search(ctx context.Context, filter url.Values, page core.Pageable) (core.Page[D], error)
}

// LatestPager searches one page of the latest versions: a versionable entity service.
type LatestPager[D any] interface {
	SearchLatest(ctx context.Context, filter url.Values, page core.Pageable) (core.Page[D], error)
}

// Find returns the DTOs matching the options: all of them, oldest update first, or the page
// o.Page, last update first.
func Find[D any](ctx context.Context, svc Searcher[D], o Options) ([]D, error) {
	if o.Limit < 0 || o.Skip < 0 {
		return nil, errors.New("--limit and --page can not be negative")
	}
	if o.Limit > maxPageSize {
		return nil, fmt.Errorf("--limit can not be more than %d: use --page for the next ones", maxPageSize)
	}
	if o.Skip > 0 && o.Limit == 0 {
		return nil, errors.New("--page applies only with --limit")
	}
	if o.Limit > 0 && o.Page == nil {
		o.Page = &Page{Number: o.Skip, Size: o.Limit}
	}
	q := url.Values{}
	if o.Page == nil {
		q = url.Values{"size": {"200"}, "sort": {"updated,asc"}}
	}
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
	if o.Page != nil {
		return find(ctx, o.Page, svc, q, o.Name == "")
	}
	if l, ok := svc.(LatestSearcher[D]); ok && o.Name == "" {
		return l.SearchLatestAll(ctx, q)
	}
	return svc.SearchAll(ctx, q)
}

// find reads the page p; latest keeps only the latest versions.
func find[D any](ctx context.Context, p *Page, svc Searcher[D], q url.Values, latest bool) ([]D, error) {
	page := core.Pageable{Page: p.Number, Size: p.Size, Sort: []string{"updated,desc"}}
	search := core.Page[D]{}
	var err error
	if l, ok := svc.(LatestPager[D]); ok && latest {
		search, err = l.SearchLatest(ctx, q, page)
	} else if s, ok := svc.(Pager[D]); ok {
		search, err = s.Search(ctx, q, page)
	} else {
		var all []D
		all, err = svc.SearchAll(ctx, q)
		search = Cut(all, page)
	}
	p.Total = search.TotalElements
	return search.Content, err
}

// Cut returns a page of all, the last updated first, for the entities Core does not page or filter
// itself (secrets, extensions).
func Cut[D any](all []D, page core.Pageable) core.Page[D] {
	all = slices.Clone(all)
	slices.SortStableFunc(all, func(a, b D) int { return updated(b).Compare(updated(a)) })
	if page.Page < 0 || page.Size <= 0 || page.Page > len(all)/page.Size {
		return core.Page[D]{Content: []D{}, TotalElements: int64(len(all)), Number: page.Page, Size: page.Size}
	}
	from := page.Page * page.Size
	to := from + min(page.Size, len(all)-from)
	return core.Page[D]{Content: all[from:to], TotalElements: int64(len(all)), Number: page.Page, Size: page.Size}
}

// updated returns when d was last updated, the zero time when it does not tell.
func updated(d any) time.Time {
	t, _ := time.Parse(time.RFC3339, output.Meta(d, "updated"))
	return t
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

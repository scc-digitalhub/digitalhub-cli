// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"math"
	"testing"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

type dto struct {
	models.Base
	models.Metadata
}

func updatedAt(id, at string) dto {
	return dto{models.Base{ID: id}, models.Metadata{"updated": at}}
}

func TestCut(t *testing.T) {
	all := []dto{updatedAt("old", "2026-01-01T00:00:00Z"), updatedAt("new", "2026-01-03T00:00:00Z"), updatedAt("mid", "2026-01-02T00:00:00Z")}
	for _, c := range []struct {
		page, size int
		want       string
	}{
		{0, 2, "new mid "}, {1, 2, "old "}, {2, 2, ""}, {0, 3, "new mid old "}, {1, 3, ""},
		{0, math.MaxInt, "new mid old "}, {math.MaxInt, 200, ""}, {math.MaxInt/200 + 1, 200, ""}, {-1, 2, ""}, {0, 0, ""},
	} {
		p := Cut(all, core.Pageable{Page: c.page, Size: c.size})
		got := ""
		for _, d := range p.Content {
			got += d.ID + " "
		}
		if got != c.want || p.TotalElements != 3 || p.Content == nil {
			t.Errorf("page %d of %d: %q of %d, want %q of 3", c.page, c.size, got, p.TotalElements, c.want)
		}
	}
	if all[0].ID != "old" {
		t.Error("the list given was changed")
	}
}

// TestCutOrdersTimes checks that times are compared as times: Core leaves out trailing zeros, so
// as text 05.1Z comes before 05Z.
func TestCutOrdersTimes(t *testing.T) {
	p := Cut([]dto{updatedAt("later", "2026-01-01T00:00:05.1Z"), updatedAt("sooner", "2026-01-01T00:00:05Z")}, core.Pageable{Size: 1})
	if p.Content[0].ID != "later" {
		t.Errorf("last updated: %s", p.Content[0].ID)
	}
}

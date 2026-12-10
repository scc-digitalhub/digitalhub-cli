// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package containerimage

import (
	"context"
	"io"
	"net/url"

	"dhcli/environment"
	"dhcli/handlers/list"
)

// ListFilter holds the filters of Core's containerimage filter, beyond the common ones.
type ListFilter struct {
	Image string
}

// List prints the containerimages matching the filters: `dhcli list containerimage`.
func List(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, filter ListFilter) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Filter = url.Values{
		"image": {filter.Image},
	}
	return list.Run(ctx, w, New(env.Core(), project), o)
}

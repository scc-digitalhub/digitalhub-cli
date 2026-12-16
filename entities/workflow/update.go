// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"context"
	"fmt"
	"io"

	"dhcli/environment"
	"dhcli/handlers/source"
	"dhcli/handlers/update"
)

// Update replaces a workflow with the object of a file: `dhcli update workflow`.
func Update(ctx context.Context, env *environment.Env, w io.Writer, id string, o update.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	dto, err := update.Build[Workflow](o, id)
	if err != nil {
		return err
	}
	c := New(env.Core(), project)
	if path, local := source.Unread(dto.Spec); local {
		// one stored with only a path, by an older client, can still be changed
		stored, err := c.Get(ctx, id)
		if err != nil {
			return err
		}
		if was, _ := source.Local(stored.Spec); was != path {
			return fmt.Errorf("%s is a local path, which update does not read: create a new version instead", path)
		}
	}
	return update.Run(ctx, w, c, Entity, id, dto, o)
}

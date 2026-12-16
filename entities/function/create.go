// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package function

import (
	"context"
	"io"

	projects "dhcli/entities/project"
	"dhcli/environment"
	"dhcli/handlers/create"
	"dhcli/handlers/source"
)

// Create creates a function: `dhcli create function`. A local path in spec.source is read or uploaded
// first.
func Create(ctx context.Context, env *environment.Env, w io.Writer, o create.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	dto, err := create.Build[Function](o, DefaultKind)
	if err != nil {
		return err
	}
	t := source.Target{Entity: Entity, Kind: dto.Kind, Project: project, Name: dto.Name, ID: dto.ID}
	store := projects.SourceStore(env, project)
	store.Resolve = o.LocalPath
	if err := source.Prepare(ctx, dto.Spec, &t, store); err != nil {
		return err
	}
	dto.ID = t.ID
	return create.Run(ctx, w, New(env.Core(), project), Entity, dto, o)
}

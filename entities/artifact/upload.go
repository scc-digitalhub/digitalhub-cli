// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/handlers/upload"
)

// Upload uploads files into an artifact, or a new one: `dhcli upload artifact`. When dhcli runs inside a
// run, a new artifact is related to it as produced_by.
func Upload(ctx context.Context, env *environment.Env, w io.Writer, id string, o upload.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	if id == "" && env.RunID() != "" {
		if o.ProducedBy, err = run.Key(ctx, env, project); err != nil {
			return err
		}
	}
	store, err := env.Files(ctx)
	if err != nil {
		return err
	}
	c := New(env.Core(), project)
	return upload.Run(ctx, w, c, c.Lifecycle, store, Entity, id, DefaultKind, o)
}

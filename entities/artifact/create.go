// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/create"
)

// Create creates an artifact: `dhcli create artifact`. path, when set, is
// the location of its files (spec.path); ready creates it READY, registering data already there.
func Create(ctx context.Context, env *environment.Env, w io.Writer, o create.Options, path string, ready bool) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	dto, err := create.Build[Artifact](o, DefaultKind)
	if err != nil {
		return err
	}
	if path != "" {
		dto.Spec = withKey(dto.Spec, "path", path)
	}
	if ready {
		dto.Status = create.Ready(dto.Status)
	}
	return create.Run(ctx, w, New(env.Core(), project), Entity, dto, o)
}

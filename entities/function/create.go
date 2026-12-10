// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package function

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/create"
)

// Create creates a function: `dhcli create function`.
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
	return create.Run(ctx, w, New(env.Core(), project), Entity, dto, o)
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/create"
)

// Create creates a workflow: `dhcli create workflow`.
func Create(ctx context.Context, env *environment.Env, w io.Writer, o create.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	dto, err := create.Build[Workflow](o, DefaultKind)
	if err != nil {
		return err
	}
	return create.Run(ctx, w, New(env.Core(), project), Entity, dto, o)
}

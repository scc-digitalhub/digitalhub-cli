// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/create"
)

// Create creates a project: `dhcli create project`. Projects live outside any project, so
// o.Project is ignored.
func Create(ctx context.Context, env *environment.Env, w io.Writer, o create.Options) error {
	o.Project = ""
	dto, err := create.Build[Project](o, DefaultKind)
	if err != nil {
		return err
	}
	return create.Run(ctx, w, New(env.Core()), Entity, dto, o)
}

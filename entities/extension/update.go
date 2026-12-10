// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package extension

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/update"
)

// Update replaces an extension with the one in a file: `dhcli update extension`.
func Update(ctx context.Context, env *environment.Env, w io.Writer, id string, o update.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	dto, err := update.Build[Extension](o, id)
	if err != nil {
		return err
	}
	return update.Run(ctx, w, New(env.Core(), project), Entity, id, dto, o)
}

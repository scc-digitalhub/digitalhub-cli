// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/update"
)

// Update replaces a project with the object of a file: `dhcli update project`.
func Update(ctx context.Context, env *environment.Env, w io.Writer, name string, o update.Options) error {
	o.Project = ""
	dto, err := update.Build[Project](o, name)
	if err != nil {
		return err
	}
	return update.Run(ctx, w, New(env.Core()), Entity, name, dto, o)
}

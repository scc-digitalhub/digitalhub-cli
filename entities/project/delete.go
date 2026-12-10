// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	del "dhcli/handlers/delete"
)

// Delete deletes a project and everything in it: `dhcli delete project`. A project's name is
// its id. Core completes the deletion in the background.
func Delete(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, name string, o del.Options) error {
	if name == "" {
		name, o.Name = o.Name, ""
	}
	return del.Run(ctx, r, w, New(env.Core()), Entity, name, o)
}

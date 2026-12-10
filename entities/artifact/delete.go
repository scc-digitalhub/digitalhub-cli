// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/environment"
	del "dhcli/handlers/delete"
)

// Delete deletes an artifact, or every version with a name: `dhcli delete artifact`.
func Delete(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, id string, o del.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	return del.Run(ctx, r, w, New(env.Core(), project), Entity, id, o)
}

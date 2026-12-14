// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret

import (
	"context"
	"io"

	"dhcli/environment"
	del "dhcli/handlers/delete"
)

// Delete deletes a secret, by name or id (ref) or by o.Name, and its value: `dhcli delete secret`.
func Delete(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, ref string, o del.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	c := New(env.Core(), project)
	s, err := c.Find(ctx, ref, o.Name)
	if err != nil {
		return err
	}
	o.Name = ""
	return del.Run(ctx, r, w, c, Entity, s.ID, o)
}

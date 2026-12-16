// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package trigger

import (
	"context"
	"errors"
	"io"

	"dhcli/environment"
	del "dhcli/handlers/delete"
)

// Delete deletes a trigger: `dhcli delete trigger`.
func Delete(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, id string, o del.Options) error {
	if o.Name != "" {
		return errors.New("triggers are deleted by id only")
	}
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	return del.Run(ctx, r, w, New(env.Core(), project), Entity, id, o)
}

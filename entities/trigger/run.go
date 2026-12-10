// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package trigger

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/run"
)

// Run starts a trigger: `dhcli run trigger`.
func Run(ctx context.Context, env *environment.Env, w io.Writer, id string, o run.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	c := New(env.Core(), project)
	return run.Trigger(ctx, w, c, c.Lifecycle, Entity, id, o)
}

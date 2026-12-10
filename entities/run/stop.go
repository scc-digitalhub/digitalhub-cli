// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/stop"
)

// Stop stops a run: `dhcli stop run`.
func Stop(ctx context.Context, env *environment.Env, w io.Writer, id string, o stop.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	c := New(env.Core(), project)
	return stop.Run(ctx, w, c, c.Lifecycle, Entity, id, o)
}

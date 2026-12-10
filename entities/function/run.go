// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package function

import (
	"context"
	"io"

	runs "dhcli/entities/run"
	"dhcli/environment"
	"dhcli/handlers/run"
)

// Run creates a run of a function for a task: `dhcli run function`.
func Run(ctx context.Context, env *environment.Env, w io.Writer, id string, o run.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	return run.Execute(ctx, w, New(env.Core(), project), runs.New(env.Core(), project), Entity, id, o)
}

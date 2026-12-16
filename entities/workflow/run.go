// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"context"
	"io"

	runs "dhcli/entities/run"
	"dhcli/environment"
	"dhcli/handlers/run"
)

// Run creates a run of a workflow for a task, and waits for it with o.Wait:
// `dhcli run workflow`.
func Run(ctx context.Context, env *environment.Env, w io.Writer, id string, o run.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	created, err := run.Execute(ctx, w, New(env.Core(), project), runs.New(env.Core(), project), Entity, id, o)
	if err != nil || !o.Wait {
		return err
	}
	return runs.Wait(ctx, env, w, created.ID, runs.WaitOptions{Project: project, Waiting: o.Waiting, Renew: o.Renew, Output: o.Output})
}

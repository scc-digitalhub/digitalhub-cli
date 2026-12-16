// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	runlog "dhcli/handlers/log"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/logs"
)

// Log prints the log of a run: `dhcli log run`.
func Log(ctx context.Context, env *environment.Env, w, errw io.Writer, id string, o runlog.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	svc := logs.New(env.Core(), core.ContextPath(project, Resource))
	return runlog.Run(ctx, w, errw, svc, Entity, id, o)
}

// Logs returns the logs of a run, one for each container, oldest first.
func Logs(ctx context.Context, env *environment.Env, project, id string) ([]logs.Log, error) {
	return logs.New(env.Core(), core.ContextPath(project, Resource)).List(ctx, id)
}

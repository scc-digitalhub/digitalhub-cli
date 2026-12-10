// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/proxy"
)

// Proxy opens the browser on the service a run exposes: `dhcli proxy run`.
func Proxy(ctx context.Context, env *environment.Env, errw io.Writer, id string, o proxy.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	if id, err = (Serving{ID: id, Name: o.Name, Function: o.Function}).Select(ctx, env, errw, project); err != nil {
		return err
	}
	return proxy.Run(ctx, env, ServiceResolver(env, project, id))
}

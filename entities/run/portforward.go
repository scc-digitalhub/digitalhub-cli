// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/portforward"
)

// PortForward forwards a local port to the service a run exposes: `dhcli port-forward run`.
func PortForward(ctx context.Context, env *environment.Env, errw io.Writer, id string, o portforward.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	if id, err = (Serving{ID: id, Name: o.Name, Function: o.Function}).Select(ctx, env, errw, project); err != nil {
		return err
	}
	if o.TCP != 0 {
		return portforward.RunTCP(ctx, env, ServiceResolver(env, project, id), o)
	}
	return portforward.Run(ctx, env, ServiceResolver(env, project, id), o)
}

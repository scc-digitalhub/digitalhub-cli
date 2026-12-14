// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/events"
)

// Events prints the projects Core notifies changes of, or the one with id, until interrupted:
// `dhcli events project`.
func Events(ctx context.Context, env *environment.Env, w, errw io.Writer, id string, o events.Options) error {
	// A project's events are on its own channels.
	o.Project = id
	return events.Run[Project](ctx, env, w, errw, Resource, id, o)
}

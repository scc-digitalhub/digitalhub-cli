// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/events"
)

// Events prints the workflows Core notifies changes of, or the one with id, until interrupted:
// `dhcli events workflow`.
func Events(ctx context.Context, env *environment.Env, w, errw io.Writer, id string, o events.Options) error {
	return events.Run[Workflow](ctx, env, w, errw, Resource, id, o)
}

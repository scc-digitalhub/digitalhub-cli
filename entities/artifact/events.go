// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/events"
)

// Events prints the artifacts Core notifies changes of, or the one with id, until interrupted:
// `dhcli events artifact`.
func Events(ctx context.Context, env *environment.Env, w, errw io.Writer, id string, o events.Options) error {
	return events.Run[Artifact](ctx, env, w, errw, Resource, id, o)
}

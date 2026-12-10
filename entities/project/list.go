// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/list"
)

// List prints the projects matching the filters: `dhcli list project`.
func List(ctx context.Context, env *environment.Env, w io.Writer, o list.Options) error {
	return list.Run(ctx, w, New(env.Core()), o)
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/get"
)

// Get prints a project: `dhcli get project`. A project's name is its id.
func Get(ctx context.Context, env *environment.Env, w io.Writer, name string, o get.Options) error {
	if name == "" {
		name, o.Name = o.Name, ""
	}
	return get.Run(ctx, w, New(env.Core()), name, o)
}

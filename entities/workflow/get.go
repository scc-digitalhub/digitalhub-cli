// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/get"
)

// Get prints a workflow: `dhcli get workflow`.
func Get(ctx context.Context, env *environment.Env, w io.Writer, id string, o get.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	return get.Run(ctx, w, New(env.Core(), project), id, o)
}

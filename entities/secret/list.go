// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/list"
)

// List prints the secrets of a project, without their values: `dhcli list secret`.
func List(ctx context.Context, env *environment.Env, w io.Writer, o list.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	return list.Run(ctx, w, New(env.Core(), project), o)
}

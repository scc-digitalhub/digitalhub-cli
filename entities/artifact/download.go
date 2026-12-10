// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/download"
)

// Download downloads the files of an artifact: `dhcli download artifact`.
func Download(ctx context.Context, env *environment.Env, w io.Writer, id string, o download.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	store, err := env.Files(ctx)
	if err != nil {
		return err
	}
	return download.Run(ctx, w, New(env.Core(), project), store, Entity, id, o)
}

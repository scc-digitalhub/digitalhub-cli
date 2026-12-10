// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/resume"
)

// Resume resumes a stopped run: `dhcli resume run`.
func Resume(ctx context.Context, env *environment.Env, w io.Writer, id string, o resume.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	return resume.Run(ctx, w, New(env.Core(), project).Lifecycle, Entity, id, o)
}

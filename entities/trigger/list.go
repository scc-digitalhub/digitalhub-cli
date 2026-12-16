// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package trigger

import (
	"context"
	"io"

	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/handlers/list"
)

// ListFilter holds the filters of Core's trigger filter, beyond the common ones.
type ListFilter struct {
	Task     string
	Function string
	Workflow string
}

// List prints the triggers matching the filters: `dhcli list trigger`.
func List(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, filter ListFilter) error {
	refs, err := run.References(ctx, env, &o, false, map[string]string{"task": filter.Task, "function": filter.Function, "workflow": filter.Workflow})
	if err != nil {
		return err
	}
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Filter = refs
	return list.Run(ctx, w, New(env.Core(), project), o)
}

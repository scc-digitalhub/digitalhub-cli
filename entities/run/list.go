// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"fmt"
	"io"
	"strings"

	"dhcli/environment"
	"dhcli/handlers/list"
	"dhcli/output"
)

// ListFilter holds the filters of Core's run filter, beyond the common ones.
type ListFilter struct {
	Task     string
	Function string
	Workflow string
	Action   string
}

// List prints the runs matching the filters: `dhcli list run`.
func List(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, filter ListFilter) error {
	refs, err := References(ctx, env, &o, true, map[string]string{"task": filter.Task, "function": filter.Function, "workflow": filter.Workflow})
	if err != nil {
		return err
	}
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Filter = refs
	o.Filter.Set("action", filter.Action)
	header := []string{"NAME", "ID", "KIND", "FUNCTION", "UPDATED", "STATE"}
	row := func(r Run) []string {
		return []string{r.Name, r.ID, r.Kind, executable(r), output.Meta(r, "updated"), string(r.State())}
	}
	return list.RunTable(ctx, w, New(env.Core(), project), o, header, row)
}

// executable returns the name of the function or workflow the run executes.
func executable(r Run) string {
	for _, k := range []string{"function", "workflow"} {
		if key, _ := r.Spec[k].(string); key != "" {
			return nameFromKey(key)
		}
	}
	return ""
}

// nameFromKey returns the name in a key: <kind>://<project>/<name>:<id> gives <name>.
func nameFromKey(key string) string {
	if i := strings.LastIndex(key, "/"); i >= 0 {
		key = key[i+1:]
	}
	name, _, _ := strings.Cut(key, ":")
	return name
}

// serviceURL returns status.service.url, when the run exposes a service.
func serviceURL(r Run) string {
	if svc, ok := r.Status["service"].(map[string]any); ok && svc["url"] != nil {
		return fmt.Sprint(svc["url"])
	}
	return ""
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"
	"net/url"

	"dhcli/environment"
	"dhcli/handlers/list"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Services prints the services: the runs with action serve, RUNNING unless o.State is set, with
// their URL: `dhcli services`.
func Services(ctx context.Context, env *environment.Env, w io.Writer, o list.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	if o.State == "" {
		o.State = string(models.StateRunning)
	}
	o.Filter = url.Values{"action": {"serve"}}
	header := []string{"NAME", "ID", "FUNCTION", "KIND", "SERVICE", "UPDATED", "STATE"}
	return list.RunTable(ctx, w, New(env.Core(), project), o, header, func(r Run) []string {
		return []string{r.Name, r.ID, executable(r), r.Kind, serviceURL(r), output.Meta(r, "updated"), string(r.State())}
	})
}

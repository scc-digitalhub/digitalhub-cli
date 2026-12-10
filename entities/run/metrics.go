// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/metrics"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

// Metrics prints the resources a run uses: `dhcli metrics run`.
func Metrics(ctx context.Context, env *environment.Env, w io.Writer, id string, o metrics.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	svc := resourcemetrics.New(env.Core(), core.ContextPath(project, Resource))
	return metrics.Run(ctx, w, svc, "Run: "+id+"  Project: "+project, id, o)
}

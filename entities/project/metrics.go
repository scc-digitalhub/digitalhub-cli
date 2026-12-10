// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/metrics"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

// Metrics prints the resources a project uses: `dhcli metrics project`. name defaults to the
// default project.
func Metrics(ctx context.Context, env *environment.Env, w io.Writer, name string, o metrics.Options) error {
	name, err := environment.Project(name)
	if err != nil {
		return err
	}
	svc := resourcemetrics.New(env.Core(), core.Path(Resource))
	return metrics.Run(ctx, w, svc, "Project: "+name, name, o)
}

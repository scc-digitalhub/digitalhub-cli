// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/get"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/extensions"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/metrics"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/relationships"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

// Get prints a run: `dhcli get run`.
func Get(ctx context.Context, env *environment.Env, w io.Writer, id string, o get.Options) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	c, base := env.Core(), core.ContextPath(project, Resource)
	return get.Run(ctx, w, New(c, project), get.Services{
		Relationships:   relationships.New(c, base),
		Metrics:         metrics.New(c, base),
		ResourceMetrics: resourcemetrics.New(c, base),
		Extensions:      extensions.New(c, base),
	}, id, o)
}

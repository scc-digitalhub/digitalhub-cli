// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/get"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/extensions"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/relationships"
)

// Get prints a project: `dhcli get project`. A project's name is its id.
func Get(ctx context.Context, env *environment.Env, w io.Writer, name string, o get.Options) error {
	if name == "" {
		name, o.Name = o.Name, ""
	}
	c, base := env.Core(), core.Path(Resource)
	return get.Run(ctx, w, New(c), get.Services{
		Relationships: relationships.New(c, base),
		Extensions:    extensions.New(c, base),
	}, name, o)
}

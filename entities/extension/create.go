// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package extension

import (
	"context"
	"fmt"
	"io"

	"dhcli/environment"
	"dhcli/handlers/create"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
)

// Create creates an extension of the entity parent with id: `dhcli create extension`. An id
// already taken is refused: Core would update that extension instead.
func Create(ctx context.Context, env *environment.Env, w io.Writer, parent, parentID string, o create.Options) error {
	p, err := parentIn(env, parent, parentID, o.Project)
	if err != nil {
		return err
	}
	o.Project = p.Project
	dto, err := create.Build[Extension](o, "")
	if err != nil {
		return err
	}
	if dto.ID != "" {
		_, err := New(env.Core(), p.Project).Get(ctx, dto.ID)
		if err == nil {
			return fmt.Errorf("extension %s already exists: use update to change it", dto.ID)
		}
		if !core.IsNotFound(err) {
			return err
		}
	}
	return create.Run(ctx, w, p, Entity, dto, o)
}

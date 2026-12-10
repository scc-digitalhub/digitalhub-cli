// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package extension

import (
	"context"
	"io"

	"dhcli/environment"
	"dhcli/handlers/list"
	"dhcli/output"
)

// List lists the extensions of the entity parent with id: `dhcli list extension`.
func List(ctx context.Context, env *environment.Env, w io.Writer, parent, parentID string, o list.Options) error {
	p, err := parentIn(env, parent, parentID, o.Project)
	if err != nil {
		return err
	}
	header := []string{"NAME", "ID", "KIND", "STATE", "PARENT"}
	return list.RunTable(ctx, w, p, o, header, func(e Extension) []string {
		return []string{e.Name, e.ID, e.Kind, output.State(e), e.Parent}
	})
}

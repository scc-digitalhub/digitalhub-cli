// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package containerimage

import (
	"context"
	"io"

	"dhcli/handlers/crud"
)

// List lists the container images of a project.
func List(ctx context.Context, out io.Writer, p crud.ListParams) error {
	return crud.List(ctx, out, Entity, p)
}

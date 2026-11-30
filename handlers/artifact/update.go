// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/handlers/crud"
)

// Update replaces an artifact with the content of a YAML file.
func Update(ctx context.Context, out io.Writer, p crud.UpdateParams) error {
	return crud.Update(ctx, out, Entity, p)
}

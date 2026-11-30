// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/handlers/crud"
)

// Delete deletes an artifact by id, or every version of it by name.
func Delete(ctx context.Context, out io.Writer, p crud.DeleteParams) error {
	return crud.Delete(ctx, out, Entity, p)
}

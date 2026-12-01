// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package artifact

import (
	"context"
	"io"

	"dhcli/handlers/crud"
)

// Get retrieves an artifact by id, or its latest version by name.
func Get(ctx context.Context, out io.Writer, p crud.GetParams) error {
	return crud.Get(ctx, out, Entity, p)
}

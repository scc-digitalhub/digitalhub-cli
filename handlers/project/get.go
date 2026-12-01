// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"io"

	"dhcli/handlers/crud"
)

// Get retrieves a project by id, or by name.
func Get(ctx context.Context, out io.Writer, p crud.GetParams) error {
	return crud.Get(ctx, out, Entity, p)
}

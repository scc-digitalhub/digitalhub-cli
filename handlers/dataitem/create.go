// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package dataitem

import (
	"context"
	"io"

	"dhcli/handlers/crud"
)

// CreateParams holds the parameters for creating a data item.
type CreateParams struct {
	crud.CreateParams
}

// Create creates a data item from a YAML file.
func Create(ctx context.Context, out io.Writer, p CreateParams) error {
	return crud.Create(ctx, out, Entity, p.CreateParams)
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"errors"
	"io"

	"dhcli/handlers/crud"
)

// CreateParams holds the parameters for creating a project.
type CreateParams struct {
	crud.CreateParams
}

// Create creates a project from a YAML file, or from a name alone.
func Create(ctx context.Context, out io.Writer, p CreateParams) error {
	if p.File == "" && p.Name == "" {
		return errors.New("either --file or --name is required")
	}
	return crud.Create(ctx, out, Entity, p.CreateParams)
}

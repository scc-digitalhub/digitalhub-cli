// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package crud

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"

	"dhcli/keys"

	crudsvc "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/crud"
)

// Create creates a resource from a YAML file, or from a name alone when the
// entity allows it.
func Create(ctx context.Context, _ io.Writer, e Entity, p CreateParams) error {
	if err := e.checkProject(p.Project); err != nil {
		return err
	}
	if p.File == "" && p.Name == "" {
		return errors.New("input file not specified: use --file")
	}

	svc, err := prepare(ctx, keys.CreateMin, keys.CreateMax)
	if err != nil {
		return err
	}

	err = svc.Create(ctx, crudsvc.CreateRequest{
		ResourceRequest: e.resource(p.Project),
		Name:            p.Name,
		FilePath:        p.File,
		ResetID:         p.ResetID,
	})
	if err != nil {
		if p.File != "" {
			return fmt.Errorf("create %s from %s failed: %w", e.Endpoint, p.File, err)
		}
		return fmt.Errorf("create %s failed: %w", e.Endpoint, err)
	}

	log.Println("Created successfully.")
	return nil
}

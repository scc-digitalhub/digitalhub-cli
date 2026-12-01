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

	"dhcli/handlers/utils"
	"dhcli/keys"

	crudsvc "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/crud"
)

// Delete deletes a resource by id, or every version of it by name, after
// asking for confirmation unless Confirm is set.
func Delete(ctx context.Context, _ io.Writer, e Entity, p DeleteParams) error {
	if err := e.checkProject(p.Project); err != nil {
		return err
	}
	if p.ID == "" && p.Name == "" {
		return errors.New("you must specify an id or --name")
	}

	svc, err := prepare(ctx, keys.DeleteMin, keys.DeleteMax)
	if err != nil {
		return err
	}

	if !p.Confirm {
		proceed, err := utils.WaitForConfirmation(deletePrompt(e, p))
		if err != nil {
			return err
		}
		if !proceed {
			log.Println("Cancelling.")
			return nil
		}
	}

	err = svc.Delete(ctx, crudsvc.DeleteRequest{
		ResourceRequest: e.resource(p.Project),
		ID:              p.ID,
		Name:            p.Name,
		Cascade:         p.Cascade,
	})
	if err != nil {
		return fmt.Errorf("delete %s failed: %w", e.Endpoint, err)
	}

	log.Println("Deleted successfully.")
	return nil
}

func deletePrompt(e Entity, p DeleteParams) string {
	if p.Prompt != "" {
		return p.Prompt
	}
	if p.ID == "" {
		return fmt.Sprintf("All versions of resource '%v' (%v) will be deleted, proceed? Y/n", p.Name, e.Endpoint)
	}
	return fmt.Sprintf("Resource %v (%v) will be deleted, proceed? Y/n", p.ID, e.Endpoint)
}

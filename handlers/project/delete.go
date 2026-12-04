// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"fmt"
	"io"
	"log"

	"dhcli/handlers/crud"
)

// Delete deletes a project by id, or by name: a project's name is its id.
// Without cascade, the resources inside the project are not deleted.
func Delete(ctx context.Context, out io.Writer, p crud.DeleteParams) error {
	if !p.Cascade {
		log.Println("WARNING: You are deleting a project without the cascade (-c) flag. Resources belonging to the project will not be deleted.")
	}
	if p.ID == "" && p.Name != "" {
		p.Prompt = fmt.Sprintf("Project '%v' will be deleted, proceed? Y/n", p.Name)
		p.ID, p.Name = p.Name, ""
	}
	return crud.Delete(ctx, out, Entity, p)
}

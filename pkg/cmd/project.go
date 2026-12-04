// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/crud"
	"dhcli/handlers/project"
)

func init() {
	e := entity(project.Entity)

	create := newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return project.Create(ctx, out, project.CreateParams{CreateParams: p})
	})
	create.Short = "Create a project from a YAML file, or from a name alone"
	create.Flags().StringP("name", "n", "", "name of the project, to create it without a file")
	createCmd.AddCommand(create)

	getCmd.AddCommand(newGetCmd(e, project.Get))
	listCmd.AddCommand(newListCmd(e, project.List))
	updateCmd.AddCommand(newUpdateCmd(e, project.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, project.Delete))
}

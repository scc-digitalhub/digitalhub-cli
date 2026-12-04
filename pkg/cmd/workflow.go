// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/crud"
	"dhcli/handlers/workflow"
)

func init() {
	e := entity(workflow.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return workflow.Create(ctx, out, workflow.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, workflow.Get))
	listCmd.AddCommand(newListCmd(e, workflow.List))
	updateCmd.AddCommand(newUpdateCmd(e, workflow.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, workflow.Delete))
}

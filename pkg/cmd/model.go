// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/crud"
	"dhcli/handlers/model"
)

func init() {
	e := entity(model.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return model.Create(ctx, out, model.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, model.Get))
	listCmd.AddCommand(newListCmd(e, model.List))
	updateCmd.AddCommand(newUpdateCmd(e, model.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, model.Delete))
}

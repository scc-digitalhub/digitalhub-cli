// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/crud"
	"dhcli/handlers/dataitem"
)

func init() {
	e := entity(dataitem.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return dataitem.Create(ctx, out, dataitem.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, dataitem.Get))
	listCmd.AddCommand(newListCmd(e, dataitem.List))
	updateCmd.AddCommand(newUpdateCmd(e, dataitem.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, dataitem.Delete))
}

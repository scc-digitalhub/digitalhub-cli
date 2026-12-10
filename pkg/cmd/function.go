// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/crud"
	"dhcli/handlers/function"
)

func init() {
	e := entity(function.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return function.Create(ctx, out, function.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, function.Get))
	listCmd.AddCommand(newListCmd(e, function.List))
	updateCmd.AddCommand(newUpdateCmd(e, function.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, function.Delete))
}

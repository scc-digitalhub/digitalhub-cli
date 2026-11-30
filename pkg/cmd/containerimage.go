// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/containerimage"
	"dhcli/handlers/crud"
)

func init() {
	e := entity(containerimage.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return containerimage.Create(ctx, out, containerimage.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, containerimage.Get))
	listCmd.AddCommand(newListCmd(e, containerimage.List))
	updateCmd.AddCommand(newUpdateCmd(e, containerimage.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, containerimage.Delete))
}

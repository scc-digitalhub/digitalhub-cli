// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/crud"
	"dhcli/handlers/trigger"
)

func init() {
	e := entity(trigger.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return trigger.Create(ctx, out, trigger.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, trigger.Get))
	listCmd.AddCommand(newListCmd(e, trigger.List))
	updateCmd.AddCommand(newUpdateCmd(e, trigger.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, trigger.Delete))
}

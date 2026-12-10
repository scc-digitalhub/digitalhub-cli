// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"

	"dhcli/handlers/artifact"
	"dhcli/handlers/crud"
)

func init() {
	e := entity(artifact.Entity)
	createCmd.AddCommand(newCreateCmd(e, func(ctx context.Context, out io.Writer, p crud.CreateParams) error {
		return artifact.Create(ctx, out, artifact.CreateParams{CreateParams: p})
	}))
	getCmd.AddCommand(newGetCmd(e, artifact.Get))
	listCmd.AddCommand(newListCmd(e, artifact.List))
	updateCmd.AddCommand(newUpdateCmd(e, artifact.Update))
	deleteCmd.AddCommand(newDeleteCmd(e, artifact.Delete))
}

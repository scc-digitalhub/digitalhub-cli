// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

// deleteCmd is the parent of the per-entity delete subcommands.
var deleteCmd = func() *cobra.Command {
	cmd := newVerbCmd("delete <entity> [<id>]", "Delete a resource by ID or name")

	cmd.PersistentFlags().StringP("name", "n", "", "alternative to id, will delete all versions of the resource")
	cmd.PersistentFlags().BoolP("confirm", "y", false, "skip the deletion confirmation prompt")
	cmd.PersistentFlags().BoolP("cascade", "c", false, "also delete related resources")

	return cmd
}()

func init() {
	pkg.RegisterCommand(deleteCmd)
}

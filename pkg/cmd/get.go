// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

// getCmd is the parent of the per-entity get subcommands.
var getCmd = func() *cobra.Command {
	cmd := newVerbCmd("get <entity> [<id>]", "Retrieve a resource")

	cmd.PersistentFlags().StringP("out", "o", "", "output format (short, json, yaml)")
	cmd.PersistentFlags().StringP("name", "n", "", "alternative to id, will retrieve the latest version")

	return cmd
}()

func init() {
	pkg.RegisterCommand(getCmd)
}

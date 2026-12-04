// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

// updateCmd is the parent of the per-entity update subcommands.
var updateCmd = func() *cobra.Command {
	cmd := newVerbCmd("update <entity> <id>", "Update a specific resource using data from a YAML file")

	cmd.PersistentFlags().StringP("file", "f", "", "path to the YAML file containing the resource data to be updated; mandatory")

	return cmd
}()

func init() {
	pkg.RegisterCommand(updateCmd)
}

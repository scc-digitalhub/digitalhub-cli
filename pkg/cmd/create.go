// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

// createCmd is the parent of the per-entity create subcommands.
var createCmd = func() *cobra.Command {
	cmd := newVerbCmd("create <entity>", "Creates a new resource from a YAML file (or a name for projects)")

	cmd.PersistentFlags().StringP("file", "f", "", "path to a YAML file containing the resource definition")
	cmd.PersistentFlags().BoolP("reset-id", "r", false, "remove the id field from the file so the server assigns a new one")

	return cmd
}()

func init() {
	pkg.RegisterCommand(createCmd)
}

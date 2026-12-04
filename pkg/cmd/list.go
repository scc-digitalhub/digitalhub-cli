// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

// listCmd is the parent of the per-entity list subcommands.
var listCmd = func() *cobra.Command {
	cmd := newVerbCmd("list <entity>", "List resources")

	cmd.PersistentFlags().StringP("out", "o", "short", "output format (short, json, yaml)")
	cmd.PersistentFlags().StringP("name", "n", "", "if specified, all versions of the resource will be listed")
	cmd.PersistentFlags().StringP("kind", "k", "", "filter by kind")
	cmd.PersistentFlags().StringP("state", "s", "", "filter by state")

	return cmd
}()

func init() {
	pkg.RegisterCommand(listCmd)
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/auth"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

var refreshCmd = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "refresh",
		Short: "Refresh access token",
		Long:  "Refresh the access token of a given environment.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return auth.RefreshHandler()
		},
	}

	return cmd
}()

func init() {
	pkg.RegisterCommand(refreshCmd)
}

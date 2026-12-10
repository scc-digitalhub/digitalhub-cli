// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/refresh"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	pkg.RegisterCommand(&cobra.Command{
		Use:   "refresh",
		Short: "Renew the access token of the environment",
		Args:  cobra.NoArgs,
		RunE:  func(*cobra.Command, []string) error { return refresh.Run() },
	})
}

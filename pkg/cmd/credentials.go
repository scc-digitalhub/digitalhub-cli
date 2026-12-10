// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/credentials"
	"dhcli/output"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	var o credentials.Options
	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Print the credentials of the environment, renewed when needed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return credentials.Run(cmd.OutOrStdout(), o)
		},
	}
	cmd.Flags().StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	cmd.Flags().StringVarP(&o.Provider, "provider", "p", "", "only the entries of a provider, e.g. dhcore, s3, trino")
	pkg.RegisterCommand(cmd)
}

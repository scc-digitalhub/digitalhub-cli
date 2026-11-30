// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/config"
	"dhcli/pkg"
	"dhcli/pkg/flags"

	"github.com/spf13/cobra"
)

var credentialsCmd = func() *cobra.Command {
	outFlag := flags.NewStringFlag("out", "o", "output format (short, json, yaml)", "")
	providerFlag := flags.NewStringFlag("provider", "p", "filter credentials by provider (e.g. dhcore, trino, s3)", "")

	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Print current environment credentials (secret values)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return config.CredentialsHandler(*outFlag.Value, *providerFlag.Value)
		},
	}

	flags.AddFlag(cmd, &outFlag)
	flags.AddFlag(cmd, &providerFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(credentialsCmd)
}

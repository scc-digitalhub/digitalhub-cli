// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"log"

	"dhcli/handlers/environment"
	"dhcli/pkg"
	"dhcli/pkg/flags"

	"github.com/spf13/cobra"
)

var registerCmd = func() *cobra.Command {
	forceFlag := flags.NewBoolFlag("force", "f", "override existing environment with different endpoint", false)
	overwriteFlag := flags.NewBoolFlag("overwrite", "", "wipe the environment's config and credentials before registering", false)

	cmd := &cobra.Command{
		Use:   "register <endpoint>",
		Short: "Register the configuration of a core instance",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			endpoint := args[0]

			if err := environment.RegisterHandler(pkg.Environment, endpoint, *forceFlag.Value, *overwriteFlag.Value); err != nil {
				log.Fatalf("Registration failed: %v", err)
			}
		},
	}

	flags.AddFlag(cmd, &forceFlag)
	flags.AddFlag(cmd, &overwriteFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(registerCmd)
}

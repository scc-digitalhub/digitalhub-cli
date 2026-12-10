// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/register"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	var force, overwrite bool
	cmd := &cobra.Command{
		Use:   "register <endpoint>",
		Short: "Register an environment: the configuration a Core instance publishes",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return register.Run(pkg.Environment, args[0], force, overwrite)
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "replace an environment registered with another endpoint")
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "wipe the environment's configuration and credentials before registering")
	pkg.RegisterCommand(cmd)
}

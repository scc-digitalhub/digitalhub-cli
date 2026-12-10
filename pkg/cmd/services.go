// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/handlers/list"
	"dhcli/output"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	var o list.Options
	cmd := &cobra.Command{
		Use:   "services",
		Short: "List the services: runs with action serve, RUNNING unless --state is given",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Services(cmd.Context(), env, cmd.OutOrStdout(), o)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&o.Name, "name", "n", "", "filter by name")
	f.StringVarP(&o.Kind, "kind", "k", "", "filter by kind")
	f.StringVarP(&o.State, "state", "s", "", "filter by state (default RUNNING)")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	pkg.RegisterCommand(cmd)
}

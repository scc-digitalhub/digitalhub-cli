// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package resume is `dhcli resume`: resume a stopped run.
package resume

import (
	"dhcli/entities/run"
	"dhcli/environment"
	"dhcli/output"

	handler "dhcli/handlers/resume"

	"github.com/spf13/cobra"
)

// Command builds `dhcli resume`.
func Command() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:   "resume <id>",
		Short: "Resume a stopped run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return run.Resume(cmd.Context(), env, cmd.OutOrStdout(), args[0], o)
		},
	}
	cmd.Flags().StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	cmd.Flags().StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	return cmd
}

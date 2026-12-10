// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"os"

	"dhcli/handlers/login"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func init() {
	var pat string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to the environment",
		Long: `Log in to the environment in the browser (OAuth2 authorization code with PKCE), or
without a browser with a personal access token: --pat, or DHCORE_PERSONAL_ACCESS_TOKEN or
DHCORE_PAT.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			for _, v := range []string{"DHCORE_PERSONAL_ACCESS_TOKEN", "DHCORE_PAT"} {
				if pat == "" {
					pat = os.Getenv(v)
				}
			}
			if pat != "" {
				return login.RunPAT(pat)
			}
			return login.Run()
		},
	}
	cmd.Flags().StringVar(&pat, "pat", "", "personal access token, to log in without a browser")
	pkg.RegisterCommand(cmd)
}

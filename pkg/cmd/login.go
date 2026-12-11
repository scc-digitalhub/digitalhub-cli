// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"dhcli/handlers/login"
	"dhcli/keys"
	"dhcli/pkg"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	var pat, username string
	var passwordStdin bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to the environment",
		Long: `Log in to the environment in the browser (OAuth2 authorization code with PKCE), or without
a browser:

  - with a personal access token: --pat, or DHCORE_PERSONAL_ACCESS_TOKEN or DHCORE_PAT;
  - with the username and password of a basic user (OAuth2 password grant): --username, or
    DHCORE_USER together with DHCORE_PASSWORD. With --username the password is read from
    standard input with --password-stdin, else from DHCORE_PASSWORD, else asked for at the
    terminal.

Flags come first; then a personal access token, then a username and password, from the
environment.`,
		Example: `  dhcli login
  dhcli login --pat "$PAT"
  dhcli login -u admin
  echo "$PASSWORD" | dhcli login -u admin --password-stdin`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if passwordStdin && username == "" {
				return errors.New("--password-stdin needs --username")
			}
			switch {
			case pat != "":
				return login.RunPAT(pat)
			case username != "":
				password, err := readPassword(cmd, passwordStdin)
				if err != nil {
					return err
				}
				return login.RunPassword(username, password)
			}

			for _, v := range []string{"DHCORE_PERSONAL_ACCESS_TOKEN", "DHCORE_PAT"} {
				if pat := os.Getenv(v); pat != "" {
					return login.RunPAT(pat)
				}
			}
			// DHCORE_USER and DHCORE_PASSWORD, from the environment or the ini file.
			if user, password := viper.GetString(keys.DhCoreUser), viper.GetString(keys.DhCorePassword); user != "" && password != "" {
				return login.RunPassword(user, password)
			}
			return login.Run(cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&pat, "pat", "", "personal access token, to log in without a browser")
	cmd.Flags().StringVarP(&username, "username", "u", "", "username, to log in without a browser with a password")
	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "read the password from standard input")
	cmd.MarkFlagsMutuallyExclusive("pat", "username")
	pkg.RegisterCommand(cmd)
}

// readPassword returns the password for --username: from standard input with fromStdin, else
// from DHCORE_PASSWORD, else asked for at the terminal without echo.
func readPassword(cmd *cobra.Command, fromStdin bool) (string, error) {
	if fromStdin {
		b, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		password := strings.TrimRight(string(b), "\r\n")
		if password == "" {
			return "", errors.New("no password on standard input")
		}
		return password, nil
	}
	if password := viper.GetString(keys.DhCorePassword); password != "" {
		return password, nil
	}

	in, ok := cmd.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(in.Fd()) {
		return "", errors.New("no password: use --password-stdin or DHCORE_PASSWORD, or run in a terminal")
	}
	fmt.Fprint(cmd.ErrOrStderr(), "Password: ")
	b, err := term.ReadPassword(in.Fd())
	fmt.Fprintln(cmd.ErrOrStderr())
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	if len(b) == 0 {
		return "", errors.New("no password")
	}
	return string(b), nil
}

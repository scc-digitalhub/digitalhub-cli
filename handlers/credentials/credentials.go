// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package credentials is `dhcli credentials`: print the credentials of the environment, after
// renewing them when needed.
package credentials

import (
	"io"

	"dhcli/environment"
	"dhcli/handlers/utils"
	"dhcli/output"
)

// Options are the flags of `dhcli credentials`.
type Options struct {
	Output string
	// Provider selects the entries of one provider, e.g. dhcore, s3, trino.
	Provider string
}

// Run prints the credentials.
func Run(w io.Writer, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	utils.CheckUpdateEnvironment()
	if err := utils.CheckCredentials(); err != nil {
		return err
	}
	entries := environment.CredentialEntries(o.Provider, o.Output)
	return output.Write(w, f, entries, func(w io.Writer) error { return output.Variables(w, entries) })
}

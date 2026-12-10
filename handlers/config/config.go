// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package config is `dhcli config`: print the configuration of the environment, without
// secrets.
package config

import (
	"io"

	"dhcli/environment"
	"dhcli/handlers/utils"
	"dhcli/output"
)

// Options are the flags of `dhcli config`.
type Options struct {
	Output string
	// Provider selects the entries of one provider, e.g. dhcore, s3, trino.
	Provider string
}

// Run prints the configuration.
func Run(w io.Writer, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	utils.CheckUpdateEnvironment()
	entries := environment.ConfigEntries(o.Provider, o.Output)
	return output.Write(w, f, entries, func(w io.Writer) error { return output.Variables(w, entries) })
}

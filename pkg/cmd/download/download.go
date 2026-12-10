// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package upload is `dhcli download`: one subcommand per entity with files, each in its own file,
// which registers itself here.
package download

import (
	"os"

	"dhcli/handlers/utils"
	"dhcli/output"

	handler "dhcli/handlers/download"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli download` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "download <entity>",
		Short: "Download the files of an artifact, a dataitem or a model",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every download command takes.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&o.Name, "name", "n", "", "download the latest version with this name, instead of an id")
	f.StringVarP(&o.Destination, "destination", "d", "", "local file or folder (default: the file, or a folder named as the entity's folder, here)")
	f.BoolVar(&o.Overwrite, "overwrite", false, "replace local files that exist")
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

// withProgress sets the progress callback of o.
func withProgress(cmd *cobra.Command, o *handler.Options) {
	o.Progress = output.Progress(cmd.ErrOrStderr(), term.IsTerminal(os.Stderr.Fd()), utils.GetGlobalLogger().IsVerbose())
}

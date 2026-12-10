// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package upload is `dhcli upload`: one subcommand per entity with files, each in its own file,
// which registers itself here.
package upload

import (
	"os"

	"dhcli/handlers/utils"
	"dhcli/output"

	handler "dhcli/handlers/upload"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli upload` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <entity>",
		Short: "Upload files into an artifact, a dataitem or a model",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// long describes every upload command.
const long = `Upload a local file or folder into the %[1]s with the given id, or into a new %[1]s
named with --name.

Core assigns the %[1]s's path (spec.path) when it has none. The %[1]s is READY when the
upload succeeds, in ERROR with the cause when it fails. A READY %[1]s gets more files with
--add, into its folder (a spec.path ending with "/"), keeping the files there; existing files
are replaced only with --overwrite.`

// bindFlags adds the flags every upload command takes.
func bindFlags(cmd *cobra.Command, o *handler.Options) {
	f := cmd.Flags()
	f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	f.StringVarP(&o.File, "file", "f", "", "local file or folder to upload")
	_ = cmd.MarkFlagRequired("file")
	f.StringVarP(&o.Name, "name", "n", "", "create a new entity, or a new version, with this name")
	f.StringVarP(&o.Kind, "kind", "k", "", "kind of the new entity")
	f.BoolVar(&o.Add, "add", false, "add files to the folder of an existing entity, also when READY")
	f.BoolVar(&o.Overwrite, "overwrite", false, "with --add, replace files that exist")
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

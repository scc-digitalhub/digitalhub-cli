// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"log"

	"dhcli/handlers/adapter"
	"dhcli/pkg"
	"dhcli/pkg/flags"

	"dhcli/handlers/utils"

	"github.com/spf13/cobra"
)

var uploadCmd = func() *cobra.Command {
	projectFlag := flags.NewStringFlag("project", "p", "Mandatory for resources other than projects", "")
	nameFlag := flags.NewStringFlag("name", "n", "Mandatory when creating a new artifact", "")
	inputFlag := flags.NewStringFlag("file", "f", "Input filename or directory; mandatory", "")
	verboseFlag := flags.NewBoolFlag("verbose", "v", "Verbose progress/logging", false)
	addFlag := flags.NewBoolFlag("add", "", "Add files to the folder of an existing entity, also when READY; requires <id>", false)
	overwriteFlag := flags.NewBoolFlag("overwrite", "", "With --add, replace files that already exist", false)

	cmd := &cobra.Command{
		Use:   "upload <resource> [<id>]",
		Short: "Upload a resource to S3",
		Long: "Upload a file or directory to S3, optionally creating a new artifact when ID is omitted.\n" +
			"With --add, files go into the folder (spec.path ending with '/') of an existing entity, also when READY, " +
			"keeping the files already there; existing files are replaced only with --overwrite.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 || len(args) > 2 {
				return errors.New("requires 1 or 2 arguments: <resource> [<id>]")
			}
			if *addFlag.Value && len(args) < 2 {
				return errors.New("the --add flag requires the <id> of an existing entity")
			}
			if *overwriteFlag.Value && !*addFlag.Value {
				return errors.New("the --overwrite flag applies only with --add")
			}
			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			id := ""
			if len(args) > 1 {
				id = args[1]
			}

			project := utils.ResolveProject(*projectFlag.Value)
			err := adapter.UploadHandler(
				pkg.Environment,
				*inputFlag.Value,
				project,
				args[0],
				id,
				*nameFlag.Value,
				*verboseFlag.Value,
				*addFlag.Value,
				*overwriteFlag.Value,
			)
			if err != nil {
				log.Fatalf("Upload failed: %v", err)
			}
		},
	}

	flags.AddFlag(cmd, &projectFlag)
	flags.AddFlag(cmd, &nameFlag)
	flags.AddFlag(cmd, &inputFlag)
	flags.AddFlag(cmd, &verboseFlag)
	flags.AddFlag(cmd, &addFlag)
	flags.AddFlag(cmd, &overwriteFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(uploadCmd)
}

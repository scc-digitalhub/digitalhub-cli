// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"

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

	cmd := &cobra.Command{
		Use:   "upload <resource> [<id>]",
		Short: "Upload a resource to S3",
		Long:  "Upload a file or directory to S3, optionally creating a new artifact when ID is omitted.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 || len(args) > 2 {
				return errors.New("requires 1 or 2 arguments: <resource> [<id>]")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) > 1 {
				id = args[1]
			}

			project := utils.ResolveProject(*projectFlag.Value)
			return adapter.UploadHandler(
				pkg.Environment,
				*inputFlag.Value,
				project,
				args[0],
				id,
				*nameFlag.Value,
				*verboseFlag.Value,
			)
		},
	}

	flags.AddFlag(cmd, &projectFlag)
	flags.AddFlag(cmd, &nameFlag)
	flags.AddFlag(cmd, &inputFlag)
	flags.AddFlag(cmd, &verboseFlag)

	return cmd
}()

func init() {
	pkg.RegisterCommand(uploadCmd)
}

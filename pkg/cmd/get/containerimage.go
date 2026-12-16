// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package get

import (
	"dhcli/entities/containerimage"
	"dhcli/environment"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

func init() { register(containerimageCmd) }

func containerimageCmd() *cobra.Command {
	var o handler.Options
	cmd := &cobra.Command{
		Use:     "containerimage [id]",
		Aliases: []string{"containerimages"},
		Short:   "Print a container image by id, or its latest version by name",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return containerimage.Get(cmd.Context(), env, cmd.OutOrStdout(), arg(args), o)
		},
	}
	bindFlags(cmd, &o, true, true, handler.Relationships, handler.Extensions, handler.Labels)
	return cmd
}

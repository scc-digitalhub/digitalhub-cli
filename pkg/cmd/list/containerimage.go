// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"dhcli/entities/containerimage"
	"dhcli/environment"

	handler "dhcli/handlers/list"

	"github.com/spf13/cobra"
)

func init() { register(containerimageCmd) }

func containerimageCmd() *cobra.Command {
	var o handler.Options
	var filter containerimage.ListFilter
	cmd := &cobra.Command{
		Use:     "containerimage",
		Aliases: []string{"containerimages"},
		Short:   "List container images",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			return containerimage.List(cmd.Context(), env, cmd.OutOrStdout(), o, filter)
		},
	}
	bindFlags(cmd, &o, true, true)
	cmd.Flags().StringVar(&filter.Image, "image", "", "filter by container image")
	return cmd
}

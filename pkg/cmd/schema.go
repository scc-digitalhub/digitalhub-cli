// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"strings"

	"dhcli/entities/artifact"
	"dhcli/entities/containerimage"
	"dhcli/entities/dataitem"
	"dhcli/entities/extension"
	"dhcli/entities/function"
	"dhcli/entities/model"
	"dhcli/entities/project"
	"dhcli/entities/run"
	"dhcli/entities/secret"
	"dhcli/entities/task"
	"dhcli/entities/trigger"
	"dhcli/entities/workflow"
	"dhcli/environment"
	"dhcli/handlers/schema"
	"dhcli/output"
	"dhcli/pkg"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/schemas"
	"github.com/spf13/cobra"
)

// schemaEntities are the entities the CLI knows, whose plural is accepted too. Core has schemas
// for others (metadata, status, ...): any name is sent to Core.
var schemaEntities = []string{
	artifact.Entity, containerimage.Entity, dataitem.Entity, extension.Entity, function.Entity,
	model.Entity, project.Entity, run.Entity, secret.Entity, task.Entity, trigger.Entity,
	workflow.Entity,
}

func init() {
	var o schema.Options
	cmd := &cobra.Command{
		Use:     "schema <entity> [kind]",
		Aliases: []string{"schemas"},
		Short:   "List the kinds of an entity, or print the schema of one kind",
		Long: "Without a kind, list the kinds Core has a schema for, e.g. `dhcli schema function`;\n" +
			"--of keeps the kinds of a parent, e.g. `dhcli schema run --of function:python`.\n" +
			"With a kind, print its fields, e.g. `dhcli schema function python`: the header names\n" +
			"the prefix they live under in an object (spec, metadata or status); -o json or -o yaml\n" +
			"prints the JSON Schema itself.",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.Load()
			if err != nil {
				return err
			}
			svc := schemas.New(env.Core(), core.Path("schemas"))
			entity := schemaEntity(args[0])
			if len(args) == 1 {
				return schema.List(cmd.Context(), cmd.OutOrStdout(), svc, entity, o)
			}
			if o.Of != "" {
				return errors.New("--of filters the list of kinds: use it without a kind")
			}
			return schema.Get(cmd.Context(), cmd.OutOrStdout(), svc, entity, args[1], o)
		},
	}
	cmd.Flags().StringVar(&o.Of, "of", "", "only the kinds of this parent, as <entity>:<kind> (e.g. function:python)")
	cmd.Flags().StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	pkg.RegisterCommand(cmd)
}

// schemaEntity is the name Core knows the entity by: lower case and, for an entity of the CLI,
// singular.
func schemaEntity(name string) string {
	name = strings.ToLower(name)
	for _, e := range schemaEntities {
		if name == e+"s" {
			return e
		}
	}
	return name
}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"

	"dhcli/handlers/crud"
	"dhcli/handlers/utils"
	"dhcli/keys"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

// entityInfo is how an entity appears on the command line.
type entityInfo struct {
	crud.Entity
	name    string   // singular subcommand name, e.g. "function"
	aliases []string // plural and short forms, e.g. "functions", "fn"
}

// entity describes how an entity appears on the command line. Its names come
// from keys.Resources: the first alias is the singular subcommand name.
func entity(e crud.Entity) entityInfo {
	names, ok := keys.Resources[e.Endpoint]
	if !ok || len(names) == 0 {
		panic(fmt.Sprintf("entity %q is not defined in keys.Resources", e.Endpoint))
	}
	return entityInfo{
		Entity:  e,
		name:    names[0],
		aliases: append([]string{e.Endpoint}, names[1:]...),
	}
}

// newVerbCmd returns a verb parent (create, get, …). It only declares the flags
// shared by its entity subcommands and defines no PersistentPreRunE, so the
// root's hook keeps running for them.
func newVerbCmd(use, short string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ArbitraryArgs,
		RunE:  verbRunE,
		// Entity flags (e.g. -p) are unknown to the parent; ignore them so an
		// unsupported entity gets the unknown entity error instead of a flag error.
		FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
	}
}

// verbRunE runs a verb parent invoked without a matching entity subcommand:
// it prints help when no entity is given and rejects unknown entities, which
// cobra would otherwise answer with help and exit code 0.
func verbRunE(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	var names []string
	for _, sub := range cmd.Commands() {
		names = append(names, sub.Name())
	}
	return fmt.Errorf("unknown entity %q for %q; supported entities: %s", args[0], cmd.CommandPath(), strings.Join(names, ", "))
}

// entityCommand returns the subcommand skeleton shared by every verb, with a
// --project flag when the entity lives inside a project.
func entityCommand(e entityInfo, use, short string, args cobra.PositionalArgs, project *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     use,
		Aliases: e.aliases,
		Short:   short,
		Args:    args,
	}
	if e.ProjectScoped {
		cmd.Flags().StringVarP(project, "project", "p", "", "project the "+e.name+" belongs to (defaults to $PROJECT_NAME)")
	}
	return cmd
}

func optionalID(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

// stringFlag and boolFlag read a flag that may be local or inherited from the verb parent.
func stringFlag(cmd *cobra.Command, name string) string {
	if f := cmd.Flags().Lookup(name); f != nil {
		return f.Value.String()
	}
	return ""
}

func boolFlag(cmd *cobra.Command, name string) bool {
	v, _ := cmd.Flags().GetBool(name)
	return v
}

func newCreateCmd(e entityInfo, run func(context.Context, io.Writer, crud.CreateParams) error) *cobra.Command {
	var project string
	cmd := entityCommand(e, e.name, "Create a "+e.name+" from a YAML file", cobra.NoArgs, &project)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return run(cmd.Context(), cmd.OutOrStdout(), crud.CreateParams{
			Project: utils.ResolveProject(project),
			Name:    stringFlag(cmd, "name"),
			File:    stringFlag(cmd, "file"),
			ResetID: boolFlag(cmd, "reset-id"),
		})
	}
	return cmd
}

func newGetCmd(e entityInfo, run func(context.Context, io.Writer, crud.GetParams) error) *cobra.Command {
	var project string
	cmd := entityCommand(e, e.name+" [<id>]", "Retrieve a "+e.name+" by id, or its latest version by name", cobra.MaximumNArgs(1), &project)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return run(cmd.Context(), cmd.OutOrStdout(), crud.GetParams{
			Env:      pkg.Environment,
			Project:  utils.ResolveProject(project),
			ID:       optionalID(args),
			Name:     stringFlag(cmd, "name"),
			Output:   stringFlag(cmd, "out"),
			Resource: cmd.CalledAs(),
		})
	}
	return cmd
}

func newListCmd(e entityInfo, run func(context.Context, io.Writer, crud.ListParams) error) *cobra.Command {
	var project string
	cmd := entityCommand(e, e.name, "List "+e.Endpoint, cobra.NoArgs, &project)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return run(cmd.Context(), cmd.OutOrStdout(), crud.ListParams{
			Env:      pkg.Environment,
			Project:  utils.ResolveProject(project),
			Name:     stringFlag(cmd, "name"),
			Kind:     stringFlag(cmd, "kind"),
			State:    stringFlag(cmd, "state"),
			Output:   stringFlag(cmd, "out"),
			Resource: cmd.CalledAs(),
		})
	}
	return cmd
}

func newUpdateCmd(e entityInfo, run func(context.Context, io.Writer, crud.UpdateParams) error) *cobra.Command {
	var project string
	cmd := entityCommand(e, e.name+" <id>", "Update a "+e.name+" using data from a YAML file", cobra.ExactArgs(1), &project)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return run(cmd.Context(), cmd.OutOrStdout(), crud.UpdateParams{
			Project: utils.ResolveProject(project),
			ID:      args[0],
			File:    stringFlag(cmd, "file"),
		})
	}
	return cmd
}

func newDeleteCmd(e entityInfo, run func(context.Context, io.Writer, crud.DeleteParams) error) *cobra.Command {
	var project string
	cmd := entityCommand(e, e.name+" [<id>]", "Delete a "+e.name+" by id, or every version of it by name", cobra.MaximumNArgs(1), &project)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return run(cmd.Context(), cmd.OutOrStdout(), crud.DeleteParams{
			Project: utils.ResolveProject(project),
			ID:      optionalID(args),
			Name:    stringFlag(cmd, "name"),
			Confirm: boolFlag(cmd, "confirm"),
			Cascade: boolFlag(cmd, "cascade"),
		})
	}
	return cmd
}

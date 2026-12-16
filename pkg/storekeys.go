// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	"fmt"
	"slices"
	"strings"

	"dhcli/storekey"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// runEntity is the entity of the commands that act on a run without naming it: log, stop, resume.
const runEntity = "run"

// acceptKeys lets every command in cmd's tree that takes an id take a key (store://...) instead:
// the key sets the id, or the name when it has none, and the project. Like guardGroups, it knows
// nothing of entities: a subcommand takes the keys of the entity it is named after.
func acceptKeys(cmd *cobra.Command) {
	for _, sub := range cmd.Commands() {
		acceptKeys(sub)
	}
	if cmd.RunE == nil {
		return
	}
	before := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if err := applyKey(cmd, args); err != nil {
			return err
		}
		if before != nil {
			return before(cmd, args)
		}
		return nil
	}
}

// applyKey replaces a key in args with its id, and sets the flags it stands for. The key is the
// only argument, or the second of a command that takes a parent and its id (extensions).
func applyKey(cmd *cobra.Command, args []string) error {
	i := len(args) - 1
	if i < 0 || i > 1 || !storekey.Is(args[i]) {
		return nil
	}
	entity := runEntity
	if i == 1 {
		entity = strings.TrimSuffix(args[0], "s")
	} else if cmd.Parent() != nil && cmd.Parent() != cmd.Root() {
		entity = cmd.Name()
	}
	k, err := UseKey(cmd, args[i], entity)
	if err != nil {
		return err
	}
	if k.ID != "" {
		args[i] = k.ID
		return nil
	}
	if i == 1 || cmd.Flags().Lookup("name") == nil {
		return fmt.Errorf("%q needs a key with an id: %s", cmd.CommandPath(), args[i])
	}
	args[i] = ""
	return cmd.Flags().Set("name", k.Name)
}

// UseKey parses the key of an entity given to cmd, and sets --project to the project it is in.
func UseKey(cmd *cobra.Command, key, entity string) (storekey.Key, error) {
	k, err := storekey.Parse(key)
	if err != nil {
		return k, err
	}
	if k.Entity != entity {
		return k, fmt.Errorf("%q takes the key of a %s, not of a %s: %s", cmd.CommandPath(), entity, k.Entity, key)
	}
	p := cmd.Flags().Lookup("project")
	if p == nil {
		return k, nil
	}
	if p.Changed && p.Value.String() != k.Project {
		return k, fmt.Errorf("the key is in project %s, not in %s as --project says: %s", k.Project, p.Value, key)
	}
	return k, cmd.Flags().Set("project", k.Project)
}

// withEntity adds the entity a key belongs to to a command line that leaves it out: `dhcli get
// <key>` is `dhcli get <entity> <key>`.
func withEntity(root *cobra.Command, args []string) []string {
	cmd, _, err := root.Find(args)
	if err != nil || !cmd.HasSubCommands() {
		return args
	}
	i := slices.IndexFunc(args, storekey.Is)
	if i < 0 || i > 0 && takesValue(cmd, args[i-1]) {
		return args
	}
	k, err := storekey.Parse(args[i])
	if err != nil {
		return args
	}
	for _, sub := range cmd.Commands() {
		if sub.Name() == k.Entity {
			return slices.Insert(slices.Clone(args), i, k.Entity)
		}
	}
	return args
}

// takesValue reports whether arg is a flag of cmd whose value is the next argument.
func takesValue(cmd *cobra.Command, arg string) bool {
	var f *pflag.Flag
	if name, ok := strings.CutPrefix(arg, "--"); ok {
		f = cmd.Flags().Lookup(name)
	} else if len(arg) == 2 && arg[0] == '-' {
		f = cmd.Flags().ShorthandLookup(arg[1:])
	}
	return f != nil && f.NoOptDefVal == ""
}

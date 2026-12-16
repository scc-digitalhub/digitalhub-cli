// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package get is `dhcli get`: one subcommand per entity, each in its own file, which registers
// itself here.
package get

import (
	"strconv"

	"dhcli/entities"
	"dhcli/output"

	handler "dhcli/handlers/get"

	"github.com/spf13/cobra"
)

var subcommands []func() *cobra.Command

func register(sub func() *cobra.Command) { subcommands = append(subcommands, sub) }

// Command builds `dhcli get` with every registered subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <entity>",
		Short: "Print an entity",
	}
	for _, sub := range subcommands {
		cmd.AddCommand(sub())
	}
	return cmd
}

// bindFlags adds the flags every get command takes, and the ones the entity cmd is named after
// allows: -p inside a project, --name when it can be addressed by name. Each of extras is a flag
// that prints that extra data instead of the entity (only one at a time).
func bindFlags(cmd *cobra.Command, o *handler.Options, extras ...handler.Extra) {
	entity := entities.Must(cmd.Name())
	f := cmd.Flags()
	if entity.Scoped {
		f.StringVarP(&o.Project, "project", "p", "", "project (default $PROJECT_NAME)")
	}
	if entity.Named {
		f.StringVarP(&o.Name, "name", "n", "", "get the latest version with this name, instead of an id")
	}
	f.StringVarP(&o.Output, "out", "o", "", output.FormatUsage)
	names := make([]string, len(extras))
	for i, e := range extras {
		names[i] = string(e)
		f.VarPF(extraFlag{o, e}, names[i], "", handler.Usage[e]).NoOptDefVal = "true"
	}
	if len(names) > 1 {
		cmd.MarkFlagsMutuallyExclusive(names...)
	}
}

// extraFlag is a boolean flag that selects the extra data e in o.
type extraFlag struct {
	o *handler.Options
	e handler.Extra
}

func (x extraFlag) String() string { return strconv.FormatBool(x.o != nil && x.o.Extra == x.e) }
func (x extraFlag) Type() string   { return "bool" }

func (x extraFlag) Set(s string) error {
	on, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	if on {
		x.o.Extra = x.e
	} else if x.o.Extra == x.e {
		x.o.Extra = ""
	}
	return nil
}

func arg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

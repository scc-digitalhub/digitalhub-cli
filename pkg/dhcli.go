// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"dhcli/handlers/utils"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var version string
var Environment string

var dhcli = &cobra.Command{
	Use:   "dhcli",
	Short: "dhcli is a tool for managing resource in core platform",
	Long:  `dhcli is a command-line utility for downloading, uploading, and managing core platform entity`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Set logger mode and debug/trace mode based on flags
		isDebug, _ := cmd.Flags().GetBool("debug")
		isTrace, _ := cmd.Flags().GetBool("trace")
		isVerbose, _ := cmd.Flags().GetBool("verbose")

		// Debug and trace flags enable verbose mode automatically
		isVerbose = isVerbose || isDebug || isTrace

		if isVerbose {
			utils.GetGlobalLogger().SetMode(utils.ModeVerbose)
		} else {
			utils.GetGlobalLogger().SetMode(utils.ModeQuiet)
		}

		// Enable the HTTP logging transport; trace takes precedence over debug
		if isTrace {
			utils.EnableTraceMode()
		} else if isDebug {
			utils.EnableDebugMode()
		}

		envFlag := cmd.Flags().Lookup("env")
		var env string
		if envFlag != nil && envFlag.Value.Type() == "string" && envFlag.Value.String() != "" {
			env = envFlag.Value.String()
		}
		if environmentFlag := cmd.Flags().Lookup("environment"); environmentFlag != nil && environmentFlag.Changed {
			env = environmentFlag.Value.String()
		}

		// Only skip config for explicit maintenance cmds
		if !(slices.Contains([]string{"register", "use", "remove", "list-env"}, cmd.Name())) {
			if err := utils.RegisterIniCfgWithViper(env); err != nil {
				return err
			}
		}

		return nil
	},
}

func init() {
	// Add persistent verbose flag to root command
	dhcli.PersistentFlags().BoolP("verbose", "v", false, "enable verbose output")
	dhcli.PersistentFlags().Bool("debug", false, "enable HTTP debug logging (request line and status only, no credentials)")
	dhcli.PersistentFlags().Bool("trace", false, "enable full HTTP trace logging; prints credentials and full payloads, do not share the output")
	dhcli.PersistentFlags().StringVarP(&Environment, "env", "e", "", "environment")
}

func Execute() {
	opts := []fang.Option{fang.WithErrorHandler(handleError)}
	utils.Version = version
	if version != "" {
		opts = append(opts, fang.WithVersion(version))
	}
	// fang prints the error itself
	if err := fang.Execute(context.Background(), dhcli, opts...); err != nil {
		os.Exit(1)
	}
}

// handleError prints an error as fang does, with the message capitalized by capitalize instead of
// fang's title case of its first word, which turns a flag name such as --python into --Python.
func handleError(w io.Writer, styles fang.Styles, err error) {
	styles.ErrorText = styles.ErrorText.Transform(capitalize)
	fang.DefaultErrorHandler(w, styles, err)
}

// capitalize upper-cases the first letter of a message that starts with a lowercase letter, and
// leaves the rest unchanged: a message starting with a flag name, or an identifier in capitals,
// stays as it is, and so does its spacing.
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if !unicode.IsLower(r) {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

// RegisterCommand adds cmd to dhcli. A command in cmd's tree that only groups subcommands
// (`dhcli get <entity>`) is made to refuse an unknown subcommand: see guardGroups.
func RegisterCommand(cmd *cobra.Command) {
	guardGroups(cmd)
	dhcli.AddCommand(cmd)
}

// guardGroups makes every command in cmd's tree that has subcommands and no action of its own
// fail on an unknown subcommand, as cobra does only for the root: otherwise `dhcli get artifcat`
// prints the help and exits 0, and `dhcli get artifcat -p x` blames -p. Without arguments the
// help is printed, as before. The subcommands are read when the command runs, so the guard knows
// nothing of entities and covers whatever registered itself.
func guardGroups(cmd *cobra.Command) {
	for _, sub := range cmd.Commands() {
		guardGroups(sub)
	}
	if !cmd.HasSubCommands() || cmd.Runnable() {
		return
	}
	if cmd.SuggestionsMinimumDistance <= 0 {
		cmd.SuggestionsMinimumDistance = 2 // cobra's default, which it sets only for the root
	}
	// The flags belong to the subcommands: ignore them here, so the unknown subcommand is reported.
	cmd.FParseErrWhitelist.UnknownFlags = true
	// Args runs before the root's PersistentPreRunE: no configuration is loaded for a typo, or
	// for the help. pflag.ErrHelp makes cobra print the help and succeed.
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return pflag.ErrHelp
		}
		return unknownSubcommand(cmd, args[0])
	}
	// Never reached: Args lets no call through. It makes the command runnable, so that Args runs.
	cmd.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
}

// unknownSubcommand is the error for name, which is none of cmd's subcommands: it names what cmd
// expects (the placeholder of its Use, e.g. entity), suggests close names and lists them all.
func unknownSubcommand(cmd *cobra.Command, name string) error {
	what := "command"
	if f := strings.Fields(cmd.Use); len(f) > 1 {
		what = strings.Trim(f[1], "<>[]")
	}
	var names []string
	for _, sub := range cmd.Commands() {
		if sub.IsAvailableCommand() {
			names = append(names, sub.Name())
		}
	}
	hint := ""
	if s := cmd.SuggestionsFor(name); len(s) > 0 {
		hint = fmt.Sprintf(" (did you mean %s?)", strings.Join(s, " or "))
	}
	return fmt.Errorf("unknown %s %q for %q%s; use one of: %s", what, name, cmd.CommandPath(), hint, strings.Join(names, ", "))
}

// Root returns the root command, with every command registered.
func Root() *cobra.Command { return dhcli }

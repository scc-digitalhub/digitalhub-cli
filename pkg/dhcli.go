// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	"context"
	"os"
	"slices"

	"dhcli/handlers/utils"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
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

		// Show final config
		//fmt.Println("📦 Final Config:")
		//for _, key := range viper.AllKeys() {
		//	fmt.Printf("%s = %v\n", key, viper.Get(key))
		//}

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
	var opts []fang.Option
	if version != "" {
		opts = append(opts, fang.WithVersion(version))
	}
	// fang prints the error itself; printing it here again would duplicate it.
	if err := fang.Execute(context.Background(), dhcli, opts...); err != nil {
		os.Exit(1)
	}
}

func RegisterCommand(cmd *cobra.Command) {
	dhcli.AddCommand(cmd)
}

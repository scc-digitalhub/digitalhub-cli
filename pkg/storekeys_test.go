// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package pkg

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestWithEntity(t *testing.T) {
	root := &cobra.Command{Use: "dhcli"}
	noop := func(*cobra.Command, []string) error { return nil }
	get, run := &cobra.Command{Use: "get"}, &cobra.Command{Use: "run", RunE: noop}
	for _, c := range []*cobra.Command{get, run} {
		f := &cobra.Command{Use: "function", RunE: noop}
		c.AddCommand(f)
		root.AddCommand(c)
	}
	run.Flags().StringP("fn-id", "i", "", "")
	root.PersistentFlags().BoolP("verbose", "v", false, "")
	const k = "store://p/function/python/f:1"
	for in, want := range map[string]string{
		"get " + k:             "get function " + k,
		"get -v " + k:          "get -v function " + k,
		"get function " + k:    "get function " + k,
		"run job -i " + k:      "run job -i " + k,
		"run job --fn-id " + k: "run job --fn-id " + k,
		"run " + k + " -t job": "run function " + k + " -t job",
	} {
		if got := strings.Join(withEntity(root, strings.Fields(in)), " "); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"dhcli/pkg"
	_ "dhcli/pkg/cmd"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var update = flag.Bool("update", false, "rewrite testdata/help.golden")

// TestHelp keeps every command, its arguments and its flags in testdata/help.golden, so that a
// change to the command line shows in review. Run with -update after an intended change.
func TestHelp(t *testing.T) {
	var b strings.Builder
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Hidden || c.Name() == "help" || c.Name() == "completion" {
			return
		}
		// as on execution, which adds --help: the golden does not depend on the tests run before
		c.InitDefaultHelpFlag()
		fmt.Fprintf(&b, "## %s\n%s\n", c.CommandPath(), c.UseLine())
		if c.Short != "" {
			fmt.Fprintf(&b, "%s\n", c.Short)
		}
		if len(c.Aliases) > 0 {
			fmt.Fprintf(&b, "aliases: %s\n", strings.Join(c.Aliases, ", "))
		}
		local := pflag.NewFlagSet(c.Name(), pflag.ContinueOnError)
		c.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
			if f.Name != "help" {
				local.AddFlag(f)
			}
		})
		b.WriteString(local.FlagUsages())
		b.WriteString("\n")
		subs := c.Commands()
		sort.Slice(subs, func(i, j int) bool { return subs[i].Name() < subs[j].Name() })
		for _, s := range subs {
			walk(s)
		}
	}
	walk(pkg.Root())

	golden := filepath.Join("testdata", "help.golden")
	if *update {
		if err := os.WriteFile(golden, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v: run go test ./pkg/cmd -update", err)
	}
	if got := b.String(); got != string(want) {
		t.Errorf("the commands differ from %s: review the change, then run go test ./pkg/cmd -update", golden)
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := 0; i < max(len(gl), len(wl)); i++ {
			var g, w string
			if i < len(gl) {
				g = gl[i]
			}
			if i < len(wl) {
				w = wl[i]
			}
			if g != w {
				t.Errorf("first difference at line %d:\n got: %q\nwant: %q", i+1, g, w)
				break
			}
		}
	}
}

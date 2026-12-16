// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"slices"
	"testing"

	"dhcli/entities"
	"dhcli/pkg"

	"github.com/spf13/cobra"
)

func subcommand(t *testing.T, parent *cobra.Command, name string) *cobra.Command {
	t.Helper()
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

// TestCommandsMatchTheEntities checks the commands against the table of entities.
func TestCommandsMatchTheEntities(t *testing.T) {
	for _, verb := range []string{"create", "get", "list", "update", "delete", "upload", "download", "run"} {
		v := subcommand(t, pkg.Root(), verb)
		for _, e := range entities.All() {
			c := subcommand(t, v, e.Name)
			want := true
			switch verb {
			case "upload", "download":
				want = e.Files
			case "run":
				want = e.Runnable || e.Name == "trigger"
			}
			if (c != nil) != want {
				t.Errorf("%s %s: exists %v, want %v", verb, e.Name, c != nil, want)
			}
			if c == nil {
				continue
			}
			if has := c.Flags().Lookup("project") != nil; has != e.Scoped {
				t.Errorf("%s %s: -p %v, want %v", verb, e.Name, has, e.Scoped)
			}
			byName := c.Flags().Lookup("name") != nil
			if verb == "get" && byName != e.Named {
				t.Errorf("get %s: --name %v, want %v", e.Name, byName, e.Named)
			}
			if verb == "delete" && e.Scoped && byName != (e.Versions || e.Unique) {
				t.Errorf("delete %s: --name %v", e.Name, byName)
			}
			if verb == "list" {
				for _, f := range []string{"task", "function", "workflow", "action", "image"} {
					if has := c.Flags().Lookup(f) != nil; has != slices.Contains(e.Filters, f) {
						t.Errorf("list %s: --%s %v", e.Name, f, has)
					}
				}
			}
		}
	}
}

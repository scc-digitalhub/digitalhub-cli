// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package archtest checks the direction of dependencies: commands (pkg) use entities, entities
// use handlers, and environment, output and input sit below them all. The MCP server
// (mcpserver) is a front end like the commands: pkg uses it, and it uses entities.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// forbidden lists, for the packages under a folder, the import prefixes they must not use.
var forbidden = map[string][]string{
	"mcpserver":   {"dhcli/pkg"},
	"handlers":    {"dhcli/entities", "dhcli/pkg", "dhcli/mcpserver"},
	"entities":    {"dhcli/pkg", "dhcli/mcpserver"},
	"environment": {"dhcli/entities", "dhcli/pkg", "dhcli/output", "dhcli/input", "dhcli/mcpserver"},
	"output":      {"dhcli/entities", "dhcli/pkg", "dhcli/handlers", "dhcli/environment", "dhcli/input", "dhcli/mcpserver"},
	"storekey":    {"dhcli/"},
	"input":       {"dhcli/entities", "dhcli/pkg", "dhcli/handlers", "dhcli/environment", "dhcli/output", "dhcli/mcpserver"},
}

func TestDependencyDirection(t *testing.T) {
	root := filepath.Join("..", "..")
	for dir, prefixes := range forbidden {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range f.Imports {
				p, _ := strconv.Unquote(imp.Path.Value)
				for _, prefix := range prefixes {
					if p == prefix || strings.HasPrefix(p, strings.TrimSuffix(prefix, "/")+"/") {
						rel, _ := filepath.Rel(root, path)
						t.Errorf("%s imports %s: %s must not depend on %s", rel, p, dir, prefix)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

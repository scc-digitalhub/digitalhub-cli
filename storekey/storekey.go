// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package storekey reads the keys Core gives entities, as Core's KeyUtils builds them:
//
//	store://<project>/<entity>/<kind>/<name>:<id>
//
// Core writes the name in lower case. The id is left out when it equals the name, as for tasks; a
// user may also leave it out, for the latest version with that name. Relationships may repeat the
// id (<id>:<id>, <name>:<id>:<id>). A project's key is store://<project>.
package storekey

import (
	"fmt"
	"slices"
	"strings"
)

// Prefix starts every key.
const Prefix = "store://"

// byID are the entities whose key ends with the id when it has no name: they are not addressed
// by name.
var byID = []string{"run", "task", "extension"}

// Key is a parsed key. Either ID or Name is set, or both.
type Key struct {
	Project string
	// Entity is the name of the entity, as in the commands: function, run, project.
	Entity string
	Kind   string
	Name   string
	ID     string
}

// Is reports whether s is written as a key.
func Is(s string) bool { return strings.HasPrefix(s, Prefix) }

// Parse parses a key.
func Parse(s string) (Key, error) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(s), Prefix)
	if !ok {
		return Key{}, fmt.Errorf("%q is not a key: it must start with %s", s, Prefix)
	}
	parts := strings.Split(strings.TrimSuffix(rest, "/"), "/")
	if slices.Contains(parts, "") {
		return Key{}, invalid(s)
	}
	switch len(parts) {
	case 1:
		return Key{Project: parts[0], Entity: "project", Name: parts[0], ID: parts[0]}, nil
	case 4:
	default:
		return Key{}, invalid(s)
	}
	k := Key{Project: parts[0], Entity: parts[1], Kind: parts[2]}
	name, id, hasID := strings.Cut(parts[3], ":")
	id = id[strings.LastIndex(id, ":")+1:]
	switch {
	case hasID && (name == "" || id == ""):
		return Key{}, invalid(s)
	case hasID:
		k.Name, k.ID = name, id
	case slices.Contains(byID, k.Entity):
		k.ID = name
	default:
		k.Name = name
	}
	return k, nil
}

func invalid(s string) error {
	return fmt.Errorf("invalid key %q: expected %s<project>/<entity>/<kind>/<name>[:<id>]", s, Prefix)
}

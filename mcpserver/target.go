// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"errors"
	"fmt"
	"slices"

	"dhcli/entities"
	"dhcli/storekey"
)

// target is what a call is about: an entity given by its key, or by its name, project and id or
// name.
type target struct {
	entities.Entity
	operations
	project  string
	id, name string
}

// ref are the arguments that address one entity.
type ref struct {
	key, project, id, name string
}

// requireProject requires a project for the entities inside one and refuses it for the others, so
// an agent never believes a project was taken into account. The commands' default project
// ($PROJECT_NAME) is never used.
func requireProject(e entities.Entity, project string) error {
	if e.Scoped && project == "" {
		return fmt.Errorf("project is required for %s", e.Name)
	}
	if !e.Scoped && project != "" {
		return fmt.Errorf("project is not allowed for %s", e.Name)
	}
	return nil
}

// find resolves the entity called name and checks its project and the other identifiers.
func find(name, project string, identifiers ...urlArg) (target, error) {
	if name == "" {
		return target{}, errors.New("give either key, or entity with its other arguments")
	}
	e, ok := entities.Find(name)
	if !ok {
		return target{}, fmt.Errorf("unknown entity %q; supported entities: %v", name, entities.Names(nil))
	}
	if err := checkIdentifiers(append([]urlArg{{"project", project}}, identifiers...)...); err != nil {
		return target{}, err
	}
	if err := requireProject(e, project); err != nil {
		return target{}, err
	}
	return target{Entity: e, operations: entityOperations[e.Name], project: project}, nil
}

// resolve finds the one entity r addresses. name is the entity given, or the only one the tool
// takes when fixed.
func resolve(name string, fixed bool, r ref) (target, error) {
	if r.key != "" {
		if !fixed && name != "" || r.project != "" || r.id != "" || r.name != "" {
			return target{}, errors.New("give either key, or the other arguments that address the entity, not both")
		}
		k, err := storekey.Parse(r.key)
		if err != nil {
			return target{}, err
		}
		if fixed && k.Entity != name {
			return target{}, fmt.Errorf("the tool takes the key of a %s, not of a %s: %s", name, k.Entity, r.key)
		}
		name, r = k.Entity, ref{project: k.Project, id: k.ID, name: k.Name}
		if r.id != "" {
			r.name = ""
		}
		if e, ok := entities.Find(name); ok && !e.Scoped {
			r.project = ""
		}
	}
	t, err := find(name, r.project, urlArg{"id", r.id}, urlArg{"name", r.name})
	if err != nil {
		return target{}, err
	}
	switch {
	case r.id == "" && r.name == "":
		return target{}, errors.New("give either key, id or name")
	case r.id != "" && r.name != "":
		return target{}, errors.New("give either id or name, not both")
	case r.name != "" && t.Scoped && !t.Named:
		return target{}, fmt.Errorf("a %s is addressed by key or id, not by name", t.Name)
	}
	t.id, t.name = r.id, r.name
	if !t.Scoped && t.id == "" {
		t.id, t.name = t.name, "" // a project's id is its name
	}
	return t, nil
}

// parentOf returns the parent of a child entity, by its key, and refuses one for the others.
func parentOf(t target, key string) (storekey.Key, error) {
	if !t.Child {
		if key != "" {
			return storekey.Key{}, fmt.Errorf("parent is not allowed for %s", t.Name)
		}
		return storekey.Key{}, nil
	}
	if key == "" {
		return storekey.Key{}, fmt.Errorf("parent is required for %s", t.Name)
	}
	k, err := storekey.Parse(key)
	if err != nil {
		return k, fmt.Errorf("parent: %w", err)
	}
	if k.ID == "" {
		return k, errors.New("parent must be a key with an id")
	}
	if k.Project != t.project {
		return k, fmt.Errorf("the parent is in project %s, not in %s", k.Project, t.project)
	}
	return k, checkIdentifiers(urlArg{"parent", k.ID})
}

// checkFilters refuses the filters the entity does not take, so an agent never believes a filter
// was applied.
func (t target) checkFilters(f listFilter) error {
	for k := range f.values() {
		if !slices.Contains(t.Filters, k) {
			if len(t.Filters) == 0 {
				return fmt.Errorf("%s does not take the %s filter; it takes name, kind and state", t.Name, k)
			}
			return fmt.Errorf("%s does not take the %s filter; besides name, kind and state it takes %v", t.Name, k, t.Filters)
		}
	}
	return nil
}

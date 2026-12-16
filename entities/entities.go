// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package entities lists the entities and what Core lets do with each: the one place the
// commands and the MCP server take these facts from.
package entities

import (
	"slices"

	"dhcli/entities/artifact"
	"dhcli/entities/containerimage"
	"dhcli/entities/dataitem"
	"dhcli/entities/extension"
	"dhcli/entities/function"
	"dhcli/entities/model"
	"dhcli/entities/project"
	"dhcli/entities/run"
	"dhcli/entities/secret"
	"dhcli/entities/task"
	"dhcli/entities/trigger"
	"dhcli/entities/workflow"
)

// Entity describes an entity.
type Entity struct {
	// Name is the entity's name in the commands, as in `dhcli get <entity>`.
	Name string
	// Scoped is set for the entities inside a project: all but project.
	Scoped bool
	// Named is set when the latest entity with a name can be addressed by it.
	Named bool
	// Versions is set when Core keeps versions of the entity: a name lists and deletes them all.
	Versions bool
	// Unique is set when there is only one with a name, which can be deleted by it.
	Unique bool
	// Filters are the list filters of the entity, besides name, kind and state.
	Filters []string
	// Files is set when the entity has files to upload and download.
	Files bool
	// Runnable is set when a task of the entity can be run.
	Runnable bool
	// Child is set when the entity is created and listed under another one, its parent.
	Child bool
}

var all = []Entity{
	{Name: project.Entity, Unique: true},
	{Name: function.Entity, Scoped: true, Named: true, Versions: true, Runnable: true},
	{Name: workflow.Entity, Scoped: true, Named: true, Versions: true, Runnable: true},
	{Name: artifact.Entity, Scoped: true, Named: true, Versions: true, Files: true},
	{Name: dataitem.Entity, Scoped: true, Named: true, Versions: true, Files: true},
	{Name: model.Entity, Scoped: true, Named: true, Versions: true, Files: true},
	{Name: containerimage.Entity, Scoped: true, Named: true, Versions: true, Filters: []string{"image"}},
	// Core keeps no versions of triggers: deleting by name is not implemented
	{Name: trigger.Entity, Scoped: true, Named: true, Filters: []string{"task", "function", "workflow"}},
	{Name: run.Entity, Scoped: true, Filters: []string{"task", "function", "workflow", "action"}},
	{Name: task.Entity, Scoped: true, Filters: []string{"function", "workflow"}},
	{Name: secret.Entity, Scoped: true, Named: true, Unique: true},
	{Name: extension.Entity, Scoped: true, Child: true},
}

// All returns the entities.
func All() []Entity { return slices.Clone(all) }

// Find returns the entity called name.
func Find(name string) (Entity, bool) {
	i := slices.IndexFunc(all, func(e Entity) bool { return e.Name == name })
	if i < 0 {
		return Entity{}, false
	}
	return all[i], true
}

// Must returns the entity called name, which must exist: for the commands, built at startup.
func Must(name string) Entity {
	e, ok := Find(name)
	if !ok {
		panic("entities: no entity " + name)
	}
	return e
}

// Names returns the names of the entities that keep accepts, or of all when it is nil.
func Names(keep func(Entity) bool) []string {
	var names []string
	for _, e := range all {
		if keep == nil || keep(e) {
			names = append(names, e.Name)
		}
	}
	return names
}

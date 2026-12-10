// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package extension is the extension entity: data attached to a project or to an entity in it,
// read and changed by id, created and listed through the entity it extends (its parent).
package extension

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"dhcli/entities/artifact"
	"dhcli/entities/containerimage"
	"dhcli/entities/dataitem"
	"dhcli/entities/function"
	"dhcli/entities/model"
	"dhcli/entities/project"
	"dhcli/entities/run"
	"dhcli/entities/workflow"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/extensions"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "extension"
	// Resource is the entity's path in Core's API.
	Resource = "extensions"
)

// Extension is the DTO.
type Extension = extensions.Extension

// Client reads, updates and deletes extensions by id.
type Client struct {
	*entity.Service[Extension]
}

// New returns the client for the extensions of project.
func New(c *core.Client, project string) Client {
	return Client{Service: entity.New[Extension](c, core.ContextPath(project, Resource))}
}

// parents are the entities that have extensions, by name, with their resource.
var parents = map[string]string{
	project.Entity:        project.Resource,
	artifact.Entity:       artifact.Resource,
	dataitem.Entity:       dataitem.Resource,
	model.Entity:          model.Resource,
	function.Entity:       function.Resource,
	workflow.Entity:       workflow.Resource,
	run.Entity:            run.Resource,
	containerimage.Entity: containerimage.Resource,
}

// Parents lists the entities that have extensions.
func Parents() []string {
	out := make([]string, 0, len(parents))
	for p := range parents {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// Parent is the extensions of one entity: created and listed through it.
type Parent struct {
	svc *extensions.Service
	id  string
	// Project is the project of the extensions.
	Project string
}

// ParentOf returns the extensions of the entity named parent (e.g. artifact, or artifacts) with
// id; projectName is the entity's project, unused for a project.
func ParentOf(c *core.Client, parent, id, projectName string) (Parent, error) {
	parent = strings.TrimSuffix(parent, "s")
	resource, ok := parents[parent]
	if !ok {
		return Parent{}, fmt.Errorf("%q has no extensions: use one of %s", parent, strings.Join(Parents(), ", "))
	}
	if parent == project.Entity {
		return Parent{svc: extensions.New(c, core.Path(resource)), id: id, Project: id}, nil
	}
	return Parent{svc: extensions.New(c, core.ContextPath(projectName, resource)), id: id, Project: projectName}, nil
}

// Create creates an extension of the parent.
func (p Parent) Create(ctx context.Context, ext Extension) (Extension, error) {
	return p.svc.Create(ctx, p.id, ext)
}

// SearchAll lists the extensions of the parent matching name, kind and state in filter.
func (p Parent) SearchAll(ctx context.Context, filter url.Values) ([]Extension, error) {
	all, err := p.svc.List(ctx, p.id)
	if err != nil {
		return nil, err
	}
	match := func(field, value string) bool { v := filter.Get(field); return v == "" || v == value }
	var out []Extension
	for _, e := range all {
		if match("name", e.Name) && match("kind", e.Kind) && match("state", string(e.State())) {
			out = append(out, e)
		}
	}
	return out, nil
}

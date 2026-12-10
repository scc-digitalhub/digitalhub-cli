// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package project is the project entity, as Core's entity-project module defines it.
package project

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "project"
	// Resource is the entity's path in Core's API.
	Resource = "projects"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = "project"
)

// Project is Core's Project DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type Project struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for projects: ProjectController (entity).
type Client struct {
	*entity.Service[Project]
}

// New returns the Client for projects of the instance.
func New(c *core.Client) Client {
	base := core.Path(Resource)
	return Client{
		Service: entity.New[Project](c, base),
	}
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package workflow is the workflow entity, as Core's entity-workflow module defines it.
package workflow

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "workflow"
	// Resource is the entity's path in Core's API.
	Resource = "workflows"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = ""
)

// Workflow is Core's Workflow DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type Workflow struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for workflows: WorkflowContextController (entity).
type Client struct {
	*entity.Versionable[Workflow]
}

// New returns the Client for workflows in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Versionable: entity.NewVersionable[Workflow](c, base),
	}
}

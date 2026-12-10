// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package model is the model entity, as Core's entity-model module defines it.
package model

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/lifecycle"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "model"
	// Resource is the entity's path in Core's API.
	Resource = "models"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = "model"
)

// Model is Core's Model DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type Model struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for models: ModelContextController (entity) and ModelLifecycleController (lifecycle).
type Client struct {
	*entity.Versionable[Model]
	// Lifecycle performs the actions of the entity's lifecycle.
	Lifecycle *lifecycle.Manager[Model]
}

// New returns the Client for models in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Versionable: entity.NewVersionable[Model](c, base),
		Lifecycle:   lifecycle.New[Model](c, base),
	}
}

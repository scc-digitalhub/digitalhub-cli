// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package dataitem is the dataitem entity, as Core's entity-dataitem module defines it.
package dataitem

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/lifecycle"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "dataitem"
	// Resource is the entity's path in Core's API.
	Resource = "dataitems"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = "dataitem"
)

// DataItem is Core's DataItem DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type DataItem struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for dataitems: DataItemContextController (entity) and DataItemLifecycleController (lifecycle).
type Client struct {
	*entity.Versionable[DataItem]
	// Lifecycle performs the actions of the entity's lifecycle.
	Lifecycle *lifecycle.Manager[DataItem]
}

// New returns the Client for dataitems in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Versionable: entity.NewVersionable[DataItem](c, base),
		Lifecycle:   lifecycle.New[DataItem](c, base),
	}
}

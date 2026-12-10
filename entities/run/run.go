// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package run is the run entity, as Core's entity-run module defines it.
package run

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/lifecycle"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "run"
	// Resource is the entity's path in Core's API.
	Resource = "runs"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = ""
)

// Run is Core's Run DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type Run struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for runs: RunContextController (entity) and RunLifecycleController (lifecycle).
type Client struct {
	*entity.Service[Run]
	// Lifecycle performs the actions of the entity's lifecycle.
	Lifecycle *lifecycle.Manager[Run]
}

// New returns the Client for runs in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Service:   entity.New[Run](c, base),
		Lifecycle: lifecycle.New[Run](c, base),
	}
}

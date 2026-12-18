// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package trigger is the trigger entity, as Core's entity-trigger module defines it.
package trigger

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/lifecycle"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "trigger"
	// Resource is the entity's path in Core's API.
	Resource = "triggers"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = ""
)

// Trigger is Core's Trigger DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO.
type Trigger struct {
	models.Base
	models.Metadata `json:"metadata,omitempty"`
	models.Spec     `json:"spec,omitempty"`
	models.Status   `json:"status,omitempty"`
}

// Client is what Core exposes for triggers, which have no versions (TriggerEntityServiceImpl): TriggerContextController (entity) and TriggerLifecycleController (lifecycle).
type Client struct {
	*entity.Service[Trigger]
	// Lifecycle performs the actions of the entity's lifecycle.
	Lifecycle *lifecycle.Manager[Trigger]
}

// New returns the Client for triggers in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Service:   entity.New[Trigger](c, base),
		Lifecycle: lifecycle.New[Trigger](c, base),
	}
}

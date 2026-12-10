// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package function is the function entity, as Core's entity-function module defines it.
package function

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "function"
	// Resource is the entity's path in Core's API.
	Resource = "functions"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = ""
)

// Function is Core's Function DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type Function struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for functions: FunctionContextController (entity).
type Client struct {
	*entity.Versionable[Function]
}

// New returns the Client for functions in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Versionable: entity.NewVersionable[Function](c, base),
	}
}

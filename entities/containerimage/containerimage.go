// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package containerimage is the containerimage entity, as Core's entity-container-image module defines it.
package containerimage

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "containerimage"
	// Resource is the entity's path in Core's API.
	Resource = "containerimages"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = ""
)

// ContainerImage is Core's ContainerImage DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type ContainerImage struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for containerimages: ContainerImageContextController (entity).
type Client struct {
	*entity.Versionable[ContainerImage]
}

// New returns the Client for containerimages in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Versionable: entity.NewVersionable[ContainerImage](c, base),
	}
}

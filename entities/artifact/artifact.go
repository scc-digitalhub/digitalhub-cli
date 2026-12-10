// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package artifact is the artifact entity, as Core's entity-artifact module defines it.
package artifact

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/lifecycle"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "artifact"
	// Resource is the entity's path in Core's API.
	Resource = "artifacts"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = "artifact"
)

// Artifact is Core's Artifact DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO, ExtensibleDTO.
type Artifact struct {
	models.Base
	models.Metadata   `json:"metadata,omitempty"`
	models.Spec       `json:"spec,omitempty"`
	models.Status     `json:"status,omitempty"`
	models.Extensions `json:"extensions,omitempty"`
}

// Client is what Core exposes for artifacts: ArtifactContextController (entity) and ArtifactLifecycleController (lifecycle).
type Client struct {
	*entity.Versionable[Artifact]
	// Lifecycle performs the actions of the entity's lifecycle.
	Lifecycle *lifecycle.Manager[Artifact]
}

// New returns the Client for artifacts in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Versionable: entity.NewVersionable[Artifact](c, base),
		Lifecycle:   lifecycle.New[Artifact](c, base),
	}
}

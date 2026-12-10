// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package task is the task entity, as Core's entity-task module defines it.
package task

import (
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "task"
	// Resource is the entity's path in Core's API.
	Resource = "tasks"
	// DefaultKind is the kind used when none is given; empty when one is required.
	DefaultKind = ""
)

// Task is Core's Task DTO: BaseDTO, SpecDTO.
type Task struct {
	models.Base
	models.Spec `json:"spec,omitempty"`
}

// Client is what Core exposes for tasks: TaskContextController (entity).
type Client struct {
	*entity.Service[Task]
}

// New returns the Client for tasks in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Service: entity.New[Task](c, base),
	}
}

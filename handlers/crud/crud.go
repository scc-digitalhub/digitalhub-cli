// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package crud implements the create, get, list, update and delete operations
// shared by every entity. Entity packages (handlers/<entity>) delegate here and
// keep only the rules that are specific to them.
package crud

import (
	"context"
	"fmt"

	"dhcli/handlers/utils"
	"dhcli/keys"

	crudsvc "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/crud"
)

// Entity describes the resource an operation applies to.
type Entity struct {
	// Endpoint is the canonical plural name in keys.Resources, e.g. "functions".
	Endpoint string
	// ProjectScoped is true for every entity that lives inside a project.
	ProjectScoped bool
}

// CreateParams holds the parameters shared by every create operation.
type CreateParams struct {
	Project string
	Name    string
	File    string
	ResetID bool
}

// GetParams holds the parameters of a get operation.
type GetParams struct {
	Env     string
	Project string
	ID      string
	Name    string
	Output  string
	// Resource is the entity name as typed by the user, echoed in the YAML header.
	Resource string
}

// ListParams holds the parameters of a list operation.
type ListParams struct {
	Env     string
	Project string
	Name    string
	Kind    string
	State   string
	Output  string
	// Resource is the entity name as typed by the user, echoed in the YAML header.
	Resource string
}

// UpdateParams holds the parameters of an update operation.
type UpdateParams struct {
	Project string
	ID      string
	File    string
}

// DeleteParams holds the parameters of a delete operation.
type DeleteParams struct {
	Project string
	ID      string
	Name    string
	Confirm bool
	Cascade bool
	// Prompt overrides the default confirmation message when not empty.
	Prompt string
}

// checkProject returns an error when a project-scoped entity has no project.
func (e Entity) checkProject(project string) error {
	if e.ProjectScoped && project == "" {
		return fmt.Errorf("project is required for %s: use --project or set PROJECT_NAME", e.Endpoint)
	}
	return nil
}

// resource addresses the entity in an SDK request. Entities that are not
// project-scoped never send a project.
func (e Entity) resource(project string) crudsvc.ResourceRequest {
	if !e.ProjectScoped {
		project = ""
	}
	return crudsvc.ResourceRequest{Project: project, Resource: e.Endpoint}
}

// headerName is the entity name echoed in the YAML header: as typed when known.
func (e Entity) headerName(typed string) string {
	if typed != "" {
		return typed
	}
	return e.Endpoint
}

// prepare runs the environment, API level and credential checks for an
// operation and returns a ready CRUD service.
func prepare(ctx context.Context, minLevel, maxLevel int) (*crudsvc.CrudService, error) {
	utils.CheckUpdateEnvironment()
	if err := utils.CheckApiLevel(keys.ApiLevelKey, minLevel, maxLevel); err != nil {
		return nil, err
	}
	if err := utils.CheckCredentials(); err != nil {
		return nil, err
	}

	svc, err := crudsvc.NewCrudService(ctx, utils.CoreSDKConfig())
	if err != nil {
		return nil, fmt.Errorf("sdk init failed: %w", err)
	}
	return svc, nil
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package secret is the secret entity, as Core's entity-secret module defines it. A secret is an
// object of a project, unique by name; its value is kept apart by the secret provider
// (Kubernetes) and read and stored by name.
package secret

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/secrets"
)

const (
	// Entity names the entity in commands and messages.
	Entity = "secret"
	// Resource is the entity's path in Core's API.
	Resource = "secrets"
	// DefaultKind is the kind used when none is given.
	DefaultKind = "secret"
	// Provider is the secret provider, the only one Core offers.
	Provider = "kubernetes"
)

// Secret is Core's Secret DTO: BaseDTO, MetadataDTO, SpecDTO, StatusDTO.
type Secret struct {
	models.Base
	models.Metadata `json:"metadata,omitempty"`
	models.Spec     `json:"spec,omitempty"`
	models.Status   `json:"status,omitempty"`
}

// Path is the spec.path of the secret named name: values are read and stored by the key of the
// path, which the CLI keeps equal to the name.
func Path(name string) string { return "secret://" + name }

// Client is what Core exposes for secrets: SecretContextController (entity and data).
type Client struct {
	*entity.Service[Secret]
	values *secrets.Service
}

// New returns the Client for secrets in project.
func New(c *core.Client, project string) Client {
	base := core.ContextPath(project, Resource)
	return Client{
		Service: entity.New[Secret](c, base),
		values:  secrets.New(c, base),
	}
}

// SearchAll returns the secrets matching filter. Core's secret search takes no filters: name,
// kind and state are matched here, exactly; other fields are ignored.
func (c Client) SearchAll(ctx context.Context, filter url.Values) ([]Secret, error) {
	all, err := c.Service.SearchAll(ctx, nil)
	if err != nil {
		return nil, err
	}
	match := func(field, value string) bool { v := filter.Get(field); return v == "" || v == value }
	var out []Secret
	for _, s := range all {
		if match("name", s.Name) && match("kind", s.Kind) && match("state", string(s.State())) {
			out = append(out, s)
		}
	}
	return out, nil
}

// GetLatestByName returns the secret named name, unique in its project; the error is a 404
// *core.Error when there is none. The name is the one of handlers/get.LatestGetter.
func (c Client) GetLatestByName(ctx context.Context, name string) (Secret, error) {
	found, err := c.SearchAll(ctx, url.Values{"name": {name}})
	if err != nil {
		return Secret{}, err
	}
	if len(found) == 0 {
		return Secret{}, &core.Error{Status: http.StatusNotFound, Message: fmt.Sprintf("no secret named %q", name)}
	}
	return found[0], nil
}

// Value returns the value of the secret named name.
func (c Client) Value(ctx context.Context, name string) (string, error) {
	values, err := c.values.Read(ctx, name)
	if err != nil {
		return "", err
	}
	v, ok := values[name]
	if !ok {
		return "", fmt.Errorf("Core returned no value for secret %s: it has none, or no secret provider is configured", name)
	}
	return v, nil
}

// SetValue stores the value of the secret named name, which must exist.
func (c Client) SetValue(ctx context.Context, name, value string) error {
	return c.values.Store(ctx, map[string]string{name: value})
}

// resolve returns id, or the id of the secret named name: one of the two is required.
func (c Client) resolve(ctx context.Context, id, name string) (string, error) {
	switch {
	case id != "" && name != "":
		return "", fmt.Errorf("use either an id or --name, not both")
	case id != "":
		return id, nil
	case name != "":
		s, err := c.GetLatestByName(ctx, name)
		return s.ID, err
	default:
		return "", fmt.Errorf("an id or --name is required")
	}
}

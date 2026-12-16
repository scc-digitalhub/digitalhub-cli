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

	"dhcli/handlers/list"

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

// Search returns a page of SearchAll: Core pages secrets, but unfiltered.
func (c Client) Search(ctx context.Context, filter url.Values, page core.Pageable) (core.Page[Secret], error) {
	all, err := c.SearchAll(ctx, filter)
	if err != nil {
		return core.Page[Secret]{}, err
	}
	return list.Cut(all, page), nil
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

// Find returns the secret with id ref, else the one named ref, or the one named name: ref or
// name is required. Names are unique in a project and are what `list secret` shows, so the
// argument of a command can be either: it is read as an id first, and only when Core has no
// secret with that id (404) is it looked up as a name. The error is a 404 *core.Error when there
// is no such secret.
func (c Client) Find(ctx context.Context, ref, name string) (Secret, error) {
	switch {
	case ref != "" && name != "":
		return Secret{}, fmt.Errorf("use either a name or id argument, or --name, not both")
	case name != "":
		return c.GetLatestByName(ctx, name)
	case ref == "":
		return Secret{}, fmt.Errorf("a secret name or id is required")
	}
	s, err := c.Get(ctx, ref)
	if !core.IsNotFound(err) {
		return s, err
	}
	s, err = c.GetLatestByName(ctx, ref)
	if core.IsNotFound(err) {
		return Secret{}, &core.Error{Status: http.StatusNotFound, Message: fmt.Sprintf("no secret with id or name %q", ref)}
	}
	return s, err
}

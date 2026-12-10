// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"

	"dhcli/environment"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

// functions is the resource of functions, read here by name only: the function entity imports
// this package, so it cannot be imported.
const functions = "functions"

// Serving selects a run that exposes a service.
type Serving struct {
	ID string
	// Name selects the latest RUNNING serve run with that name.
	Name string
	// Function selects the latest RUNNING serve run of the function with that name.
	Function string
}

// Select returns the id of the run s selects, telling errw which run it picked when it was not
// given by id.
func (s Serving) Select(ctx context.Context, env *environment.Env, errw io.Writer, project string) (string, error) {
	set := 0
	for _, v := range []string{s.ID, s.Name, s.Function} {
		if v != "" {
			set++
		}
	}
	if set != 1 {
		return "", errors.New("give one of: a run id, --name, --function")
	}
	if s.ID != "" {
		return s.ID, nil
	}

	filter := url.Values{"state": {string(models.StateRunning)}, "action": {"serve"}}
	what := "name " + s.Name
	if s.Name != "" {
		filter.Set("name", s.Name)
	} else {
		fn, err := entity.NewVersionable[struct{ models.Base }](env.Core(), core.ContextPath(project, functions)).GetLatestByName(ctx, s.Function)
		if err != nil {
			return "", fmt.Errorf("function %s: %w", s.Function, err)
		}
		filter.Set("function", fmt.Sprintf("%s://%s/%s", fn.Kind, project, fn.Name))
		what = "function " + s.Function
	}
	page, err := New(env.Core(), project).Search(ctx, filter, core.Pageable{Size: 1, Sort: []string{"created,desc"}})
	if err != nil {
		return "", err
	}
	if len(page.Content) == 0 {
		return "", fmt.Errorf("no RUNNING serve run with %s in project %s", what, project)
	}
	r := page.Content[0]
	fmt.Fprintf(errw, "Using run %s, the latest serving one with %s (created %s)\n", r.ID, what, output.Meta(r, "created"))
	return r.ID, nil
}

// ServiceResolver returns a function that reads the URL of the service the run with id exposes.
func ServiceResolver(env *environment.Env, project, id string) func(context.Context) (string, error) {
	c := New(env.Core(), project)
	return func(ctx context.Context) (string, error) {
		r, err := c.Get(ctx, id)
		if err != nil {
			return "", fmt.Errorf("run %s: %w", id, err)
		}
		u := serviceURL(r)
		if u == "" {
			return "", fmt.Errorf("run %s exposes no service (status.service.url), it is %s", id, r.State())
		}
		return u, nil
	}
}

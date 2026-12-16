// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"fmt"
	"net/url"

	"dhcli/environment"
	"dhcli/handlers/list"
	runner "dhcli/handlers/run"
	"dhcli/storekey"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/entity"
)

// References returns the filters by function, workflow and task of runs, triggers and tasks as Core
// matches them: by the reference in their spec, kind://project/name:id (kind://project/id for a
// task). A filter may also be a key, which gives the project when o has none; anything else is
// passed on as it is. anyVersion tells that Core also matches a reference without an id, with
// every version: it does for runs only.
func References(ctx context.Context, env *environment.Env, o *list.Options, anyVersion bool, filters map[string]string) (url.Values, error) {
	out := url.Values{}
	for field, v := range filters {
		if !storekey.Is(v) {
			out.Set(field, v)
			continue
		}
		k, err := storekey.Parse(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", field, err)
		}
		if k.Entity != field {
			return nil, fmt.Errorf("%s: %s is the key of a %s", field, v, k.Entity)
		}
		if o.Project == "" {
			o.Project = k.Project
		}
		if k.Project != o.Project {
			return nil, fmt.Errorf("%s: %s is not in project %s", field, v, o.Project)
		}
		if field == "task" {
			out.Set(field, k.Kind+"://"+k.Project+"/"+k.ID)
			continue
		}
		if k.ID == "" && !anyVersion {
			return nil, fmt.Errorf("%s: the key must have an id: %s", field, v)
		}
		// the name in a key is in lower case, the one in a reference is not: read it
		c := entity.NewVersionable[struct{ models.Base }](env.Core(), core.ContextPath(k.Project, field+"s"))
		var e struct{ models.Base }
		if k.ID != "" {
			e, err = c.Get(ctx, k.ID)
		} else {
			e, err = c.GetLatestByName(ctx, k.Name)
		}
		switch {
		case core.IsNotFound(err) && k.ID != "" && k.Name != "":
			// deleted: what it was run as is still there, and the key tells its name in most cases
			e.Base = models.Base{ID: k.ID, Name: k.Name, Kind: k.Kind, Project: k.Project}
		case core.IsNotFound(err) && k.ID == "":
			return nil, fmt.Errorf("%s: no %s named %s; a key has names in lower case: use the key with the id", field, field, k.Name)
		case err != nil:
			return nil, fmt.Errorf("%s %s: %w", field, v, err)
		}
		if k.ID != "" {
			out.Set(field, runner.Reference(e))
		} else {
			out.Set(field, e.Kind+"://"+e.Project+"/"+e.Name)
		}
	}
	return out, nil
}

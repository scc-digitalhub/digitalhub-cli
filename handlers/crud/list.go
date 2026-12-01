// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package crud

import (
	"context"
	"fmt"
	"io"

	"dhcli/handlers/utils"
	"dhcli/keys"

	crudsvc "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/crud"
)

// List retrieves every resource of an entity, optionally filtered, and prints them.
func List(ctx context.Context, out io.Writer, e Entity, p ListParams) error {
	if err := e.checkProject(p.Project); err != nil {
		return err
	}

	svc, err := prepare(ctx, keys.ListMin, keys.ListMax)
	if err != nil {
		return err
	}

	params := map[string]string{
		"name":  p.Name,
		"kind":  p.Kind,
		"state": p.State,
		"size":  "200",
		"sort":  "updated,asc",
	}
	if p.Name != "" {
		params["versions"] = "all"
	}

	elements, _, err := svc.ListAllPages(ctx, crudsvc.ListRequest{
		ResourceRequest: e.resource(p.Project),
		Params:          params,
	})
	if err != nil {
		return fmt.Errorf("list %s failed: %w", e.Endpoint, err)
	}

	switch utils.TranslateFormat(p.Output) {
	case "json":
		return utils.PrintJSONList(out, elements)
	case "yaml":
		utils.FprintCommentForYaml(out, p.Env, e.headerName(p.Resource), p.Output, p.Project, p.Name, p.Kind, p.State)
		return utils.PrintYAMLList(out, elements)
	default:
		utils.PrintShortList(out, elements)
		return nil
	}
}

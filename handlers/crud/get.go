// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package crud

import (
	"context"
	"errors"
	"fmt"
	"io"

	"dhcli/handlers/utils"
	"dhcli/keys"

	crudsvc "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/crud"
)

// Get retrieves a resource by id, or the latest version by name, and prints it.
func Get(ctx context.Context, out io.Writer, e Entity, p GetParams) error {
	if err := e.checkProject(p.Project); err != nil {
		return err
	}
	if p.ID == "" && p.Name == "" {
		return errors.New("you must specify an id or --name")
	}

	svc, err := prepare(ctx, keys.GetMin, keys.GetMax)
	if err != nil {
		return err
	}

	body, _, err := svc.Get(ctx, crudsvc.GetRequest{
		ResourceRequest: e.resource(p.Project),
		ID:              p.ID,
		Name:            p.Name,
	})
	if err != nil {
		return fmt.Errorf("get %s failed: %w", e.Endpoint, err)
	}

	switch utils.TranslateFormat(p.Output) {
	case "json":
		return utils.PrintJSON(out, p.ID, body)
	case "yaml":
		utils.FprintCommentForYaml(out, p.Env, e.headerName(p.Resource), p.Output, p.Project, p.Name, p.ID)
		return utils.PrintYAML(out, p.ID, body)
	default:
		return utils.PrintShort(out, body)
	}
}

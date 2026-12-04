// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package crud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"dhcli/keys"

	crudsvc "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/crud"
	"sigs.k8s.io/yaml"
)

// Update replaces a resource with the content of a YAML file.
func Update(ctx context.Context, _ io.Writer, e Entity, p UpdateParams) error {
	if p.File == "" {
		return errors.New("input file not specified: use --file")
	}
	if err := e.checkProject(p.Project); err != nil {
		return err
	}

	body, err := updateBody(e, p)
	if err != nil {
		return err
	}

	svc, err := prepare(ctx, keys.UpdateMin, keys.UpdateMax)
	if err != nil {
		return err
	}

	err = svc.Update(ctx, crudsvc.UpdateRequest{
		ResourceRequest: e.resource(p.Project),
		ID:              p.ID,
		Body:            body,
	})
	if err != nil {
		return fmt.Errorf("update %s failed: %w", e.Endpoint, err)
	}

	log.Println("Updated successfully.")
	return nil
}

// updateBody reads the YAML file and turns it into the JSON request body,
// refusing a file whose id does not match the id being updated.
func updateBody(e Entity, p UpdateParams) ([]byte, error) {
	file, err := os.ReadFile(p.File)
	if err != nil {
		return nil, fmt.Errorf("failed to read YAML file %s: %w", p.File, err)
	}
	jsonBytes, err := yaml.YAMLToJSON(file)
	if err != nil {
		return nil, fmt.Errorf("failed to convert YAML to JSON in %s: %w", p.File, err)
	}

	var jsonMap map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &jsonMap); err != nil {
		return nil, fmt.Errorf("failed to parse %s after JSON conversion: %w", p.File, err)
	}

	if jsonMap["id"] != nil && jsonMap["id"] != p.ID {
		return nil, fmt.Errorf(
			"specified ID (%v) and ID found in file (%v) do not match; are you sure you are trying to update the correct resource?",
			p.ID, jsonMap["id"],
		)
	}

	delete(jsonMap, "user")
	if e.ProjectScoped {
		jsonMap["project"] = p.Project
	}

	body, err := json.Marshal(jsonMap)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal: %w", err)
	}
	return body, nil
}

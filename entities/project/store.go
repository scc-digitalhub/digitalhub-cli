// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"errors"
	"fmt"

	"dhcli/environment"
	"dhcli/handlers/source"
)

// SourceStore returns where the archives of the code of functions and workflows in project go: the
// default store of its configuration (spec.config.default_files_store), otherwise the environment's.
func SourceStore(env *environment.Env, project string) source.Store {
	return source.Store{
		Files: env.Files,
		Default: func(ctx context.Context) (string, error) {
			p, err := New(env.Core()).Get(ctx, project)
			if err != nil {
				return "", fmt.Errorf("project %s: %w", project, err)
			}
			config, _ := p.Spec["config"].(map[string]any)
			if store, _ := config["default_files_store"].(string); store != "" {
				return store, nil
			}
			if store := env.DefaultFilesStore(); store != "" {
				return store, nil
			}
			return "", errors.New("no default store for files: neither the project nor the environment has one")
		},
	}
}

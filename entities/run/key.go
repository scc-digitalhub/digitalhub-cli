// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package run

import (
	"context"
	"fmt"

	"dhcli/environment"
)

// Key returns the key of the run dhcli runs inside (run_id), for relationships to it.
func Key(ctx context.Context, env *environment.Env, project string) (string, error) {
	r, err := New(env.Core(), project).Get(ctx, env.RunID())
	if err != nil {
		return "", fmt.Errorf("run %s, which dhcli runs inside: %w", env.RunID(), err)
	}
	return r.Key, nil
}

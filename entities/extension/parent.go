// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package extension

import (
	"strings"

	"dhcli/entities/project"
	"dhcli/environment"
)

// parentIn returns the extensions of the entity parent with id; projectFlag is its project, or
// the default project. A project is its own project.
func parentIn(env *environment.Env, parent, id, projectFlag string) (Parent, error) {
	name := ""
	if strings.TrimSuffix(parent, "s") != project.Entity {
		var err error
		if name, err = environment.Project(projectFlag); err != nil {
			return Parent{}, err
		}
	}
	return ParentOf(env.Core(), parent, id, name)
}

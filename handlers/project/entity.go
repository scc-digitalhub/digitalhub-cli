// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package project implements the CRUD operations for projects, including the
// rules that only apply to them: creation from a name alone, deletion by name
// and the cascade warning.
package project

import "dhcli/handlers/crud"

// Entity describes this entity to the shared CRUD core and the command line.
// Projects are not scoped to another project.
var Entity = crud.Entity{Endpoint: "projects", ProjectScoped: false}

// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package artifact implements the CRUD operations for artifacts.
package artifact

import "dhcli/handlers/crud"

// Entity describes this entity to the shared CRUD core and the command line.
var Entity = crud.Entity{Endpoint: "artifacts", ProjectScoped: true}

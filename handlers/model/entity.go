// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package model implements the CRUD operations for models.
package model

import "dhcli/handlers/crud"

// Entity describes this entity to the shared CRUD core and the command line.
var Entity = crud.Entity{Endpoint: "models", ProjectScoped: true}

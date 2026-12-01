// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package dataitem implements the CRUD operations for data items.
package dataitem

import "dhcli/handlers/crud"

// Entity describes this entity to the shared CRUD core and the command line.
var Entity = crud.Entity{Endpoint: "dataitems", ProjectScoped: true}

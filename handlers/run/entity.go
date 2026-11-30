// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package run implements the CRUD operations for runs. Runs are created by
// the "dhcli run" action and are not updated by hand, so only get, list and
// delete exist.
package run

import "dhcli/handlers/crud"

// Entity describes this entity to the shared CRUD core and the command line.
var Entity = crud.Entity{Endpoint: "runs", ProjectScoped: true}

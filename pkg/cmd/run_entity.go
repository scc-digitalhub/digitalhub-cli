// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/handlers/run"
)

// Runs only support get, list and delete: they are created by the "dhcli run"
// action (pkg/cmd/run.go) and are not updated by hand.
func init() {
	e := entity(run.Entity)
	getCmd.AddCommand(newGetCmd(e, run.Get))
	listCmd.AddCommand(newListCmd(e, run.List))
	deleteCmd.AddCommand(newDeleteCmd(e, run.Delete))
}

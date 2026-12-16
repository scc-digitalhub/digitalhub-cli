// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"dhcli/pkg"
	"dhcli/pkg/cmd/create"
	"dhcli/pkg/cmd/delete"
	"dhcli/pkg/cmd/download"
	"dhcli/pkg/cmd/events"
	"dhcli/pkg/cmd/get"
	"dhcli/pkg/cmd/list"
	"dhcli/pkg/cmd/log"
	"dhcli/pkg/cmd/metrics"
	"dhcli/pkg/cmd/portforward"
	"dhcli/pkg/cmd/proxy"
	"dhcli/pkg/cmd/resume"
	"dhcli/pkg/cmd/run"
	"dhcli/pkg/cmd/stop"
	"dhcli/pkg/cmd/update"
	"dhcli/pkg/cmd/upload"
	"dhcli/pkg/cmd/wait"
)

// The commands acting on entities: `dhcli <verb> <entity>`. Each verb lists its entities.
func init() {
	pkg.RegisterCommand(create.Command())
	pkg.RegisterCommand(get.Command())
	pkg.RegisterCommand(list.Command())
	pkg.RegisterCommand(update.Command())
	pkg.RegisterCommand(delete.Command())
	pkg.RegisterCommand(events.Command())
	pkg.RegisterCommand(run.Command())
	pkg.RegisterCommand(wait.Command())
	pkg.RegisterCommand(stop.Command())
	pkg.RegisterCommand(resume.Command())
	pkg.RegisterCommand(upload.Command())
	pkg.RegisterCommand(download.Command())
	pkg.RegisterCommand(log.Command())
	pkg.RegisterCommand(metrics.Command())
	pkg.RegisterCommand(proxy.Command())
	pkg.RegisterCommand(portforward.Command())
}

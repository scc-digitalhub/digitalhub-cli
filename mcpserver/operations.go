// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"io"

	"dhcli/entities"
	"dhcli/entities/artifact"
	"dhcli/entities/containerimage"
	"dhcli/entities/dataitem"
	"dhcli/entities/extension"
	"dhcli/entities/function"
	"dhcli/entities/model"
	"dhcli/entities/project"
	"dhcli/entities/run"
	"dhcli/entities/secret"
	"dhcli/entities/task"
	"dhcli/entities/trigger"
	"dhcli/entities/workflow"
	"dhcli/environment"
	"dhcli/handlers/create"
	del "dhcli/handlers/delete"
	"dhcli/handlers/download"
	"dhcli/handlers/get"
	"dhcli/handlers/list"
	"dhcli/handlers/update"
	"dhcli/handlers/upload"
	"dhcli/storekey"
)

// listFilter holds the filters only some entities take: see entities.Entity.Filters.
type listFilter struct {
	Function, Workflow, Task, Action, Image string
	// Parent is the parent of the entities listed, for a child entity.
	Parent storekey.Key
}

// values returns the filters that are set, by argument name.
func (f listFilter) values() map[string]string {
	out := map[string]string{}
	for k, v := range map[string]string{"function": f.Function, "workflow": f.Workflow, "task": f.Task, "action": f.Action, "image": f.Image} {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

// operations are the functions the commands call for an entity, with one signature for all.
type operations struct {
	get      func(ctx context.Context, env *environment.Env, w io.Writer, id string, o get.Options) error
	list     func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, f listFilter) error
	create   func(ctx context.Context, env *environment.Env, w io.Writer, o create.Options, parent storekey.Key) error
	update   func(ctx context.Context, env *environment.Env, w io.Writer, id string, o update.Options) error
	delete   func(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, id string, o del.Options) error
	upload   func(ctx context.Context, env *environment.Env, w io.Writer, id string, o upload.Options) error
	download func(ctx context.Context, env *environment.Env, w io.Writer, id string, o download.Options) error
}

// plainList adapts the list function of an entity without filters of its own.
func plainList(fn func(context.Context, *environment.Env, io.Writer, list.Options) error) func(context.Context, *environment.Env, io.Writer, list.Options, listFilter) error {
	return func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, _ listFilter) error {
		return fn(ctx, env, w, o)
	}
}

// plainCreate adapts the create function of an entity without a parent.
func plainCreate(fn func(context.Context, *environment.Env, io.Writer, create.Options) error) func(context.Context, *environment.Env, io.Writer, create.Options, storekey.Key) error {
	return func(ctx context.Context, env *environment.Env, w io.Writer, o create.Options, _ storekey.Key) error {
		return fn(ctx, env, w, o)
	}
}

// pathCreate adapts the create function of an entity that also takes its path from a flag: an
// agent gives it in the definition.
func pathCreate(fn func(context.Context, *environment.Env, io.Writer, create.Options, string) error) func(context.Context, *environment.Env, io.Writer, create.Options, storekey.Key) error {
	return func(ctx context.Context, env *environment.Env, w io.Writer, o create.Options, _ storekey.Key) error {
		return fn(ctx, env, w, o, "")
	}
}

// entityOperations has the operations of every entity; what each entity allows is in entities.
var entityOperations = map[string]operations{
	project.Entity: {
		get: project.Get, list: plainList(project.List), create: plainCreate(project.Create), update: project.Update, delete: project.Delete,
	},
	function.Entity: {
		get: function.Get, list: plainList(function.List), create: plainCreate(function.Create), update: function.Update, delete: function.Delete,
	},
	workflow.Entity: {
		get: workflow.Get, list: plainList(workflow.List), create: plainCreate(workflow.Create), update: workflow.Update, delete: workflow.Delete,
	},
	artifact.Entity: {
		get: artifact.Get, list: plainList(artifact.List), create: pathCreate(artifact.Create), update: artifact.Update, delete: artifact.Delete,
		upload: artifact.Upload, download: artifact.Download,
	},
	dataitem.Entity: {
		get: dataitem.Get, list: plainList(dataitem.List), create: pathCreate(dataitem.Create), update: dataitem.Update, delete: dataitem.Delete,
		upload: dataitem.Upload, download: dataitem.Download,
	},
	model.Entity: {
		get: model.Get, list: plainList(model.List), create: pathCreate(model.Create), update: model.Update, delete: model.Delete,
		upload: model.Upload, download: model.Download,
	},
	containerimage.Entity: {
		get: containerimage.Get, create: plainCreate(containerimage.Create), update: containerimage.Update, delete: containerimage.Delete,
		list: func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, f listFilter) error {
			return containerimage.List(ctx, env, w, o, containerimage.ListFilter{Image: f.Image})
		},
	},
	trigger.Entity: {
		get: trigger.Get, create: plainCreate(trigger.Create), update: trigger.Update, delete: trigger.Delete,
		list: func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, f listFilter) error {
			return trigger.List(ctx, env, w, o, trigger.ListFilter{Task: f.Task, Function: f.Function, Workflow: f.Workflow})
		},
	},
	run.Entity: {
		get: run.Get, create: plainCreate(run.Create), update: run.Update, delete: run.Delete,
		list: func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, f listFilter) error {
			return run.List(ctx, env, w, o, run.ListFilter{Task: f.Task, Function: f.Function, Workflow: f.Workflow, Action: f.Action})
		},
	},
	task.Entity: {
		get: task.Get, create: plainCreate(task.Create), update: task.Update, delete: task.Delete,
		list: func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, f listFilter) error {
			return task.List(ctx, env, w, o, task.ListFilter{Function: f.Function, Workflow: f.Workflow})
		},
	},
	// the value of a secret is never read or taken: it would go through the agent
	secret.Entity: {
		get: func(ctx context.Context, env *environment.Env, w io.Writer, id string, o get.Options) error {
			return secret.Get(ctx, env, w, id, o, false)
		},
		list: plainList(secret.List),
		create: func(ctx context.Context, env *environment.Env, w io.Writer, o create.Options, _ storekey.Key) error {
			return secret.Create(ctx, env, nil, w, o, secret.Value{})
		},
		update: func(ctx context.Context, env *environment.Env, w io.Writer, id string, o update.Options) error {
			return secret.Update(ctx, env, nil, w, id, "", o, secret.Value{})
		},
		delete: secret.Delete,
	},
	extension.Entity: {
		get: extension.Get, update: extension.Update, delete: extension.Delete,
		list: func(ctx context.Context, env *environment.Env, w io.Writer, o list.Options, f listFilter) error {
			return extension.List(ctx, env, w, f.Parent.Entity, f.Parent.ID, o)
		},
		create: func(ctx context.Context, env *environment.Env, w io.Writer, o create.Options, parent storekey.Key) error {
			return extension.Create(ctx, env, w, parent.Entity, parent.ID, o)
		},
	},
}

// checkOperations panics when an entity of the table, perhaps a new one, has no operations here.
func checkOperations() {
	for _, e := range entities.All() {
		op := entityOperations[e.Name]
		if op.get == nil || op.list == nil || op.create == nil || op.update == nil || op.delete == nil ||
			e.Files && (op.upload == nil || op.download == nil) || e.Runnable && starters[e.Name] == nil {
			panic("mcpserver: operations missing for " + e.Name)
		}
	}
}

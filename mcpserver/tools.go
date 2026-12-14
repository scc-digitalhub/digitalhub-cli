// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io"

	"dhcli/entities"
	"dhcli/handlers/create"
	del "dhcli/handlers/delete"
	"dhcli/handlers/get"
	"dhcli/handlers/list"
	"dhcli/handlers/update"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// getInput is the input of get_entity.
type getInput struct {
	Key     string `json:"key,omitempty" jsonschema:"the key of the entity (store://...), instead of entity, project, id and name; without an id in it, the latest version"`
	Entity  string `json:"entity,omitempty" jsonschema:"the type of entity, when key is not given"`
	Project string `json:"project,omitempty" jsonschema:"the project the entity belongs to; required with every entity except project"`
	ID      string `json:"id,omitempty" jsonschema:"the id of the entity; a project's id is its name"`
	Name    string `json:"name,omitempty" jsonschema:"the name of the entity, instead of its id, to get its latest version; not for runs, tasks and extensions"`
	Full    bool   `json:"full,omitempty" jsonschema:"return the whole status, not only its state and message: the files and metrics of a model, the outputs of a run, the URL of a service, Kubernetes details. It can be very large"`
}

// Page sizes of list_entities.
const (
	defaultPageSize = 50
	maxPageSize     = 200
)

// listInput is the input of list_entities.
type listInput struct {
	Entity   string `json:"entity" jsonschema:"the type of entity to list"`
	Project  string `json:"project,omitempty" jsonschema:"the project to list entities of; required with every entity except project"`
	Parent   string `json:"parent,omitempty" jsonschema:"only for extension, and required: the key of the entity to list the extensions of"`
	Name     string `json:"name,omitempty" jsonschema:"only entities with this name, every version of it; without it, only the latest version of each entity"`
	Kind     string `json:"kind,omitempty" jsonschema:"only entities of this kind, e.g. python or python+job:run"`
	State    string `json:"state,omitempty" jsonschema:"only entities in this state, e.g. READY or COMPLETED"`
	Function string `json:"function,omitempty" jsonschema:"only for run, task and trigger: those of this function, by its key"`
	Workflow string `json:"workflow,omitempty" jsonschema:"only for run, task and trigger: those of this workflow, by its key"`
	Task     string `json:"task,omitempty" jsonschema:"only for run and trigger: those of this task, by its key"`
	Action   string `json:"action,omitempty" jsonschema:"only for run: those of this action, e.g. build, job or serve"`
	Image    string `json:"image,omitempty" jsonschema:"only for containerimage: those of this container image"`
	Size     *int   `json:"size,omitempty" jsonschema:"how many entities a page has: 1 to 200, default 50"`
	Page     int    `json:"page,omitempty" jsonschema:"the page to return, from 0, the last updated entities first"`
	Full     bool   `json:"full,omitempty" jsonschema:"return whole entities instead of summaries"`
}

// listOutput is the result of list_entities.
type listOutput struct {
	Items    []any `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	NextPage *int  `json:"next_page,omitempty"`
}

// createInput is the input of create_entity.
type createInput struct {
	Entity     string         `json:"entity" jsonschema:"the type of entity to create"`
	Project    string         `json:"project,omitempty" jsonschema:"the project to create the entity in; required with every entity except project"`
	Parent     string         `json:"parent,omitempty" jsonschema:"only for extension, and required: the key of the entity to extend"`
	Definition map[string]any `json:"definition,omitempty" jsonschema:"the whole entity: name, kind, metadata and spec. For the code of a function or workflow, set spec.source to {source, handler} with source the absolute path of a local file, folder or .zip, or a git+https, http(s) or s3 URL; never put the code here. Required, except for a project created from a name"`
	Name       string         `json:"name,omitempty" jsonschema:"only for project: create a project with just this name, instead of giving a definition"`
	ResetID    bool           `json:"reset_id,omitempty" jsonschema:"ignore the id in the definition, to create a new entity from a copy of an existing one"`
}

// updateInput is the input of update_entity.
type updateInput struct {
	Key        string         `json:"key,omitempty" jsonschema:"the key of the entity (store://...), with its id, instead of entity, project and id"`
	Entity     string         `json:"entity,omitempty" jsonschema:"the type of entity, when key is not given"`
	Project    string         `json:"project,omitempty" jsonschema:"the project the entity belongs to; required with every entity except project"`
	ID         string         `json:"id,omitempty" jsonschema:"the id of the entity; a project's id is its name"`
	Definition map[string]any `json:"definition" jsonschema:"the whole entity, as get_entity returns it, with what you change: it replaces the stored one, except its status, which is kept"`
	Force      bool           `json:"force,omitempty" jsonschema:"also replace a spec Core otherwise keeps; requires the owner or an admin"`
}

// deleteInput is the input of delete_entity.
type deleteInput struct {
	Key     string `json:"key,omitempty" jsonschema:"the key of the entity (store://...), instead of entity, project, id and name. Without an id in it, ALL versions are deleted"`
	Entity  string `json:"entity,omitempty" jsonschema:"the type of entity, when key is not given"`
	Project string `json:"project,omitempty" jsonschema:"the project the entity belongs to; required with every entity except project"`
	ID      string `json:"id,omitempty" jsonschema:"the id of the entity to delete; a project's id is its name"`
	Name    string `json:"name,omitempty" jsonschema:"the name of the entity, instead of its id: deletes ALL its versions"`
	NoWait  bool   `json:"no_wait,omitempty" jsonschema:"return once the deletion has started, instead of waiting for Core to complete it"`
}

// register adds the read tools, and the write tools when allowWrite is set: a tool the agent
// cannot see cannot be called.
func (t *tools) register(s *mcp.Server, allowWrite bool) {
	checkOperations()
	addTool(s, &mcp.Tool{
		Name:  "get_entity",
		Title: "Get entity",
		Description: "Get one entity, by key or by id, or by name to get its latest version. " +
			"Of its status only the state and message are returned, unless full is set. The value of a secret is never returned.",
		InputSchema: entitySchema[getInput](nil),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.getEntity)

	addTool(s, &mcp.Tool{
		Name:  "list_entities",
		Title: "List entities",
		Description: "List entities, the last updated first, as summaries (key, id, name, kind, state, created, updated) " +
			"unless full is set: the latest version of each, or every version of one name. Filter by kind or state, " +
			"and runs, tasks, triggers and container images by their own filters. " +
			"total counts every match; next_page is set when there are more. Entities that change between two calls move to the first page.",
		InputSchema: entitySchema[listInput](nil),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.listEntities)

	t.registerLogs(s)
	t.registerMetrics(s)
	t.registerWait(s)

	if !allowWrite {
		return
	}
	addTool(s, &mcp.Tool{
		Name:  "create_entity",
		Title: "Create entity",
		Description: "Create an entity from its definition, and return it with its key. For an entity with versions, " +
			"an existing name gets a new version. The code of a function or workflow is read from local files, or fetched from a URL, " +
			"named in definition.spec.source.source. A secret is created without its value: the user sets it with `dhcli update secret`.",
		InputSchema: entitySchema[createInput](nil),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, t.createEntity)

	addTool(s, &mcp.Tool{
		Name:  "update_entity",
		Title: "Update entity",
		Description: "Replace an entity with the given definition and return it. Get the entity first and change what you need: " +
			"fields left out are not kept, except the status.",
		InputSchema: entitySchema[updateInput](nil),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, t.updateEntity)

	addTool(s, &mcp.Tool{
		Name:  "delete_entity",
		Title: "Delete entity",
		Description: "Delete an entity by key or id, or ALL versions of it by name, and wait until Core has removed it and what it owns. " +
			"Deleting a project deletes everything in it. Only delete what the user asked to delete.",
		InputSchema: entitySchema[deleteInput](nil),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, t.deleteEntity)

	t.registerRuns(s)
	t.registerTransfers(s)
}

func (t *tools) getEntity(ctx context.Context, _ *mcp.CallToolRequest, in getInput) (*mcp.CallToolResult, entity, error) {
	x, err := resolve(in.Entity, false, ref{in.Key, in.Project, in.ID, in.Name})
	if err != nil {
		return nil, entity{}, err
	}
	ctx, env, done, err := t.begin(ctx, t.callTimeout)
	if err != nil {
		return nil, entity{}, err
	}
	defer done()
	e, err := callJSON[entity](func(w io.Writer) error {
		return x.get(ctx, env, w, x.id, get.Options{Project: x.project, Name: x.name, Output: jsonOutput})
	})
	if err != nil {
		return nil, entity{}, toolError("get "+x.Name, err)
	}
	return nil, e.shown(in.Full), nil
}

func (t *tools) listEntities(ctx context.Context, _ *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, listOutput, error) {
	x, err := find(in.Entity, in.Project, urlArg{"name", in.Name}, urlArg{"kind", in.Kind}, urlArg{"state", in.State})
	if err != nil {
		return nil, listOutput{}, err
	}
	f := listFilter{Function: in.Function, Workflow: in.Workflow, Task: in.Task, Action: in.Action, Image: in.Image}
	if err := x.checkFilters(f); err != nil {
		return nil, listOutput{}, err
	}
	if f.Parent, err = parentOf(x, in.Parent); err != nil {
		return nil, listOutput{}, err
	}
	page := list.Page{Number: in.Page, Size: defaultPageSize}
	if in.Size != nil {
		page.Size = *in.Size
	}
	if page.Size < 1 || page.Size > maxPageSize {
		return nil, listOutput{}, fmt.Errorf("size must be between 1 and %d", maxPageSize)
	}
	if page.Number < 0 {
		return nil, listOutput{}, errors.New("page must not be negative")
	}

	ctx, env, done, err := t.begin(ctx, t.callTimeout)
	if err != nil {
		return nil, listOutput{}, err
	}
	defer done()
	found, err := callJSON[[]entity](func(w io.Writer) error {
		return x.list(ctx, env, w, list.Options{Project: in.Project, Name: in.Name, Kind: in.Kind, State: in.State, Page: &page, Output: jsonOutput}, f)
	})
	if err != nil {
		return nil, listOutput{}, toolError("list "+x.Name, err)
	}

	out := listOutput{Items: make([]any, 0, len(found)), Total: page.Total, Page: page.Number}
	if page.Total > 0 && int64(page.Number) < (page.Total-1)/int64(page.Size) {
		next := page.Number + 1
		out.NextPage = &next
	}
	for _, e := range found {
		if in.Full {
			out.Items = append(out.Items, e)
		} else {
			out.Items = append(out.Items, e.summary())
		}
	}
	return nil, out, nil
}

func (t *tools) createEntity(ctx context.Context, _ *mcp.CallToolRequest, in createInput) (*mcp.CallToolResult, entity, error) {
	x, err := find(in.Entity, in.Project, urlArg{"name", in.Name})
	if err != nil {
		return nil, entity{}, err
	}
	parent, err := parentOf(x, in.Parent)
	if err != nil {
		return nil, entity{}, err
	}
	if err := checkDefinition(x, in.Definition, in.Name); err != nil {
		return nil, entity{}, err
	}

	// the code may have to be uploaded
	ctx, env, done, err := t.begin(ctx, t.transferTimeout)
	if err != nil {
		return nil, entity{}, err
	}
	defer done()
	e, err := callJSON[entity](func(w io.Writer) error {
		o := create.Options{Project: in.Project, Object: in.Definition, Name: in.Name, ResetID: in.ResetID, LocalPath: t.dirs.code, Output: jsonOutput}
		return x.create(ctx, env, w, o, parent)
	})
	if err != nil {
		return nil, entity{}, toolError("create "+x.Name, err)
	}
	return nil, e.shown(false), nil
}

func (t *tools) updateEntity(ctx context.Context, _ *mcp.CallToolRequest, in updateInput) (*mcp.CallToolResult, entity, error) {
	x, err := resolve(in.Entity, false, ref{key: in.Key, project: in.Project, id: in.ID})
	if err != nil {
		return nil, entity{}, err
	}
	if x.id == "" {
		return nil, entity{}, errors.New("the key must have an id: one version is updated")
	}
	if len(in.Definition) == 0 {
		return nil, entity{}, errors.New("definition must not be empty: it replaces the stored entity")
	}

	ctx, env, done, err := t.begin(ctx, t.callTimeout)
	if err != nil {
		return nil, entity{}, err
	}
	defer done()
	e, err := callJSON[entity](func(w io.Writer) error {
		o := update.Options{Project: x.project, Object: in.Definition, KeepStatus: true, Force: in.Force, Output: jsonOutput}
		return x.update(ctx, env, w, x.id, o)
	})
	if err != nil {
		return nil, entity{}, toolError("update "+x.Name, err)
	}
	return nil, e.shown(false), nil
}

// deleteOutput is the result of delete_entity.
type deleteOutput struct {
	// Key is the key of the entity, when one was deleted.
	Key string `json:"key,omitempty"`
	del.Result
}

func (t *tools) deleteEntity(ctx context.Context, _ *mcp.CallToolRequest, in deleteInput) (*mcp.CallToolResult, deleteOutput, error) {
	x, err := resolve(in.Entity, false, ref{in.Key, in.Project, in.ID, in.Name})
	if err != nil {
		return nil, deleteOutput{}, err
	}
	if x.name != "" && !x.Versions && !x.Unique {
		return nil, deleteOutput{}, fmt.Errorf("a %s is deleted by key or id only: find it with get_entity or list_entities", x.Name)
	}

	o := del.Options{Project: x.project, Name: x.name, Yes: true, Wait: !in.NoWait, Output: jsonOutput}
	if o.Wait {
		o.Timeout = t.deleteWait
	}
	ctx, env, done, err := t.begin(ctx, t.callTimeout+o.Timeout)
	if err != nil {
		return nil, deleteOutput{}, err
	}
	defer done()
	var out deleteOutput
	if x.id != "" || x.Unique {
		e, err := callJSON[entity](func(w io.Writer) error {
			return x.get(ctx, env, w, x.id, get.Options{Project: x.project, Name: x.name, Output: jsonOutput})
		})
		if err != nil {
			return nil, out, toolError("delete "+x.Name, err)
		}
		out.Key = e.Key
	}
	out.Result, err = callJSON[del.Result](func(w io.Writer) error { return x.delete(ctx, env, nil, w, x.id, o) })
	if err != nil {
		return nil, deleteOutput{}, toolError("delete "+x.Name, err)
	}
	return nil, out, nil
}

// checkDefinition requires a definition with a name for every entity except project, which takes
// either one or just a name.
func checkDefinition(x target, definition map[string]any, name string) error {
	switch {
	case x.Scoped && name != "":
		return errors.New("name is only for project: put the name in definition")
	case name != "" && definition != nil:
		return errors.New("give either definition or name, not both")
	case name != "":
		return nil
	case definition == nil:
		return fmt.Errorf("definition is required for %s", x.Name)
	}
	if n, _ := definition["name"].(string); n == "" {
		return errors.New(`definition must have a "name" string`)
	}
	return nil
}

// mustSchema infers the input schema of In.
func mustSchema[In any]() *jsonschema.Schema {
	schema, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("mcpserver: input schema: %v", err))
	}
	return schema
}

// enumSchema infers the input schema of In and restricts its property to values.
func enumSchema[In any](property string, values []string) *jsonschema.Schema {
	schema := mustSchema[In]()
	p, ok := schema.Properties[property]
	if !ok {
		panic("mcpserver: input type has no " + property + " property")
	}
	for _, v := range values {
		p.Enum = append(p.Enum, v)
	}
	return schema
}

// entitySchema infers the input schema of In and restricts its entity property to the entities
// keep accepts, or to all of them when it is nil.
func entitySchema[In any](keep func(entities.Entity) bool) *jsonschema.Schema {
	return enumSchema[In]("entity", entities.Names(keep))
}

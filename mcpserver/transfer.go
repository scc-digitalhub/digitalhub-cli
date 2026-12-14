// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"dhcli/entities"
	"dhcli/handlers/download"
	"dhcli/handlers/get"
	"dhcli/handlers/upload"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// uploadInput is the input of upload_files.
type uploadInput struct {
	Path      string `json:"path" jsonschema:"the absolute path of a file or folder on this computer to upload"`
	Key       string `json:"key,omitempty" jsonschema:"the key of an existing entity to upload into (store://...), instead of entity, project and id: one in the CREATED state, or with add any state"`
	Entity    string `json:"entity,omitempty" jsonschema:"the type of entity to upload to, when key is not given"`
	Project   string `json:"project,omitempty" jsonschema:"the project of the entity"`
	ID        string `json:"id,omitempty" jsonschema:"the id of an existing entity to upload into"`
	Name      string `json:"name,omitempty" jsonschema:"create a new entity, or a new version of it, with this name for the files, instead of giving id"`
	Kind      string `json:"kind,omitempty" jsonschema:"with name: the kind of the new entity, e.g. table for a data item; default the entity's base kind"`
	Add       bool   `json:"add,omitempty" jsonschema:"with an existing entity: add the files to its folder, also when it is READY"`
	Overwrite bool   `json:"overwrite,omitempty" jsonschema:"with add: replace files that already exist"`
}

// downloadInput is the input of download_files.
type downloadInput struct {
	Destination string `json:"destination" jsonschema:"the absolute path of the folder on this computer to download into; it is created if needed"`
	Key         string `json:"key,omitempty" jsonschema:"the key of the entity (store://...), instead of entity, project, id and name; without an id in it, the latest version"`
	Entity      string `json:"entity,omitempty" jsonschema:"the type of entity to download the files of, when key is not given"`
	Project     string `json:"project,omitempty" jsonschema:"the project of the entity"`
	ID          string `json:"id,omitempty" jsonschema:"the id of the entity"`
	Name        string `json:"name,omitempty" jsonschema:"the name of the entity, instead of its id, to download its latest version"`
	Overwrite   bool   `json:"overwrite,omitempty" jsonschema:"replace files that already exist in destination; without it the download fails on them"`
}

// downloadOutput is the result of download_files.
type downloadOutput struct {
	Key   string          `json:"key"`
	Files []download.File `json:"files"`
}

func hasFiles(e entities.Entity) bool { return e.Files }

func (t *tools) registerTransfers(s *mcp.Server) {
	addTool(s, &mcp.Tool{
		Name:  "upload_files",
		Title: "Upload files",
		Description: "Upload a file or folder from this computer to the platform: into a new artifact, " +
			"data item or model (name, with kind for e.g. a table), into an existing one in the CREATED state (key or id), " +
			"or added to the folder of an existing one (with add). Returns the entity, READY. " +
			"Only upload what the user asked to share.",
		InputSchema: entitySchema[uploadInput](hasFiles),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, t.uploadFiles)

	addTool(s, &mcp.Tool{
		Name:  "download_files",
		Title: "Download files",
		Description: "Download the files of an artifact, data item or model to a folder on this computer. " +
			"Existing files are not replaced unless overwrite is set. Returns each file's local path and size.",
		InputSchema: entitySchema[downloadInput](hasFiles),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, t.downloadFiles)
}

func (t *tools) uploadFiles(ctx context.Context, _ *mcp.CallToolRequest, in uploadInput) (*mcp.CallToolResult, entity, error) {
	if in.Key != "" && in.Name != "" {
		return nil, entity{}, errors.New("give either key, or name to create a new entity, not both")
	}
	x, err := resolveFiles(in.Entity, ref{in.Key, in.Project, in.ID, in.Name})
	if err != nil {
		return nil, entity{}, err
	}
	if in.Key != "" && x.id == "" {
		return nil, entity{}, errors.New("the key must have an id: files are uploaded into one version")
	}
	if in.Kind != "" && in.Name == "" {
		return nil, entity{}, errors.New("kind applies only with name, to a new entity")
	}
	if err := checkIdentifiers(urlArg{"kind", in.Kind}); err != nil {
		return nil, entity{}, err
	}
	path, err := t.dirs.readable(in.Path)
	if err != nil {
		return nil, entity{}, fmt.Errorf("path: %w", err)
	}

	ctx, env, done, err := t.begin(ctx, t.transferTimeout)
	if err != nil {
		return nil, entity{}, err
	}
	defer done()
	e, err := callJSON[entity](func(w io.Writer) error {
		o := upload.Options{Project: x.project, File: path, Name: x.name, Kind: in.Kind, Add: in.Add, Overwrite: in.Overwrite, Output: jsonOutput}
		return x.upload(ctx, env, w, x.id, o)
	})
	if err != nil {
		return nil, entity{}, toolError("upload", err)
	}
	return nil, e.shown(false), nil
}

func (t *tools) downloadFiles(ctx context.Context, _ *mcp.CallToolRequest, in downloadInput) (*mcp.CallToolResult, downloadOutput, error) {
	x, err := resolveFiles(in.Entity, ref{in.Key, in.Project, in.ID, in.Name})
	if err != nil {
		return nil, downloadOutput{}, err
	}
	destination, err := t.dirs.resolve(in.Destination)
	if err != nil {
		return nil, downloadOutput{}, fmt.Errorf("destination: %w", err)
	}
	if err := t.dirs.writable(destination); err != nil {
		return nil, downloadOutput{}, fmt.Errorf("destination: %w", err)
	}
	// a folder: the command would write a single file as destination itself
	if st, err := os.Stat(destination); err == nil && !st.IsDir() {
		return nil, downloadOutput{}, errors.New("destination is an existing file: give a folder")
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return nil, downloadOutput{}, fmt.Errorf("cannot use destination: %w", err)
	}

	ctx, env, done, err := t.begin(ctx, t.transferTimeout)
	if err != nil {
		return nil, downloadOutput{}, err
	}
	defer done()
	e, err := callJSON[entity](func(w io.Writer) error {
		return x.get(ctx, env, w, x.id, get.Options{Project: x.project, Name: x.name, Output: jsonOutput})
	})
	if err != nil {
		return nil, downloadOutput{}, toolError("download", err)
	}
	// The names of the files come from the platform, and destination may hold links that lead out
	// of it: download aside, then move the files without following any.
	aside, err := os.MkdirTemp(destination, ".dhcli-download-")
	if err != nil {
		return nil, downloadOutput{}, fmt.Errorf("cannot use destination: %w", err)
	}
	defer os.RemoveAll(aside)
	files, err := callJSON[[]download.File](func(w io.Writer) error {
		return x.download(ctx, env, w, e.ID, download.Options{Project: x.project, Destination: aside, Output: jsonOutput})
	})
	if err != nil {
		return nil, downloadOutput{}, toolError("download", err)
	}
	for _, f := range files {
		name, err := filepath.Rel(aside, f.Path)
		if err != nil {
			return nil, downloadOutput{}, err
		}
		// a link inside the folder may lead to what is refused
		target, err := realPath(filepath.Join(destination, name))
		if err != nil {
			return nil, downloadOutput{}, fmt.Errorf("download: %w", err)
		}
		if err := t.dirs.writable(target); err != nil {
			return nil, downloadOutput{}, fmt.Errorf("download: %w", err)
		}
	}
	if err := moveInto(destination, aside, files, in.Overwrite); err != nil {
		return nil, downloadOutput{}, fmt.Errorf("download: %w", err)
	}
	return nil, downloadOutput{Key: e.Key, Files: files}, nil
}

// moveInto moves the files, downloaded below aside, to the same place below destination, and sets
// their new paths. None is moved when one exists, unless overwrite is set. Every step stays inside
// destination, whatever links are in it.
func moveInto(destination, aside string, files []download.File, overwrite bool) error {
	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()
	names := make([]string, len(files))
	var exist []string
	for i, f := range files {
		if names[i], err = filepath.Rel(aside, f.Path); err != nil {
			return err
		}
		st, err := root.Lstat(names[i])
		switch {
		case err == nil && st.IsDir():
			return fmt.Errorf("%s is a folder in destination: it is not replaced by a file", names[i])
		case err == nil:
			exist = append(exist, names[i])
		case !errors.Is(err, fs.ErrNotExist):
			return err
		}
	}
	if len(exist) > 0 && !overwrite {
		return fmt.Errorf("%s already in destination: set overwrite to replace them", strings.Join(exist, ", "))
	}
	for i, name := range names {
		if dir := filepath.Dir(name); dir != "." {
			if err := root.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := root.Rename(filepath.Join(filepath.Base(aside), name), name); err != nil {
			return err
		}
		files[i].Path = filepath.Join(destination, name)
	}
	return nil
}

// resolveFiles resolves an entity with files.
func resolveFiles(name string, r ref) (target, error) {
	x, err := resolve(name, false, r)
	if err == nil && !x.Files {
		return target{}, fmt.Errorf("a %s has no files to transfer; supported entities: %v", x.Name, entities.Names(hasFiles))
	}
	return x, err
}

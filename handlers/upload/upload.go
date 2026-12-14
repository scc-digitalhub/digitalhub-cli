// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package upload is what `dhcli upload <entity>` does for any entity with files (artifacts,
// dataitems, models): write local files to the entity's path and track it in its state.
//
// The entity is created when no id is given. It enters UPLOADING with the upload action, Core
// assigning spec.path when missing; the files are written there, and the entity becomes READY
// with status.files, or ERROR with the cause. An interrupted upload (Ctrl+C) ends in ERROR too:
// left UPLOADING, with part of the files, the entity could not be uploaded into again.
package upload

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"dhcli/input"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

// Action is the lifecycle action that enters UPLOADING.
const Action = "upload"

// finishTimeout bounds the update of the final state (READY or ERROR), which is sent even after
// an interruption.
const finishTimeout = 30 * time.Second

// maxStatusFiles is the most entries written in status.files: longer lists are written empty,
// the convention for "no cached list, read the store".
const maxStatusFiles = 100

// Options are the flags every upload command takes.
type Options struct {
	Project string
	// File is the local file or folder to upload.
	File string
	// Name and Kind create a new entity, or a new version, when no id is given.
	Name string
	Kind string
	// Add adds files to the folder of an existing entity, also when READY, keeping the files
	// there; Overwrite replaces the ones that exist.
	Add       bool
	Overwrite bool
	Output    string
	// Progress, when set, receives the progress of the transfer.
	Progress func(files.Progress)
	// ProducedBy, when set, is the key of the run that produces a new entity.
	ProducedBy string
}

// Service is an entity service.
type Service[D any] interface {
	Create(ctx context.Context, dto D) (D, error)
	Get(ctx context.Context, id string) (D, error)
	Patch(ctx context.Context, id string, dto D, force bool) (D, error)
}

// Performer performs lifecycle actions: a lifecycle manager.
type Performer[D any] interface {
	Perform(ctx context.Context, id, action string) (D, error)
}

// Run uploads o.File into the entity with id, or into a new one named o.Name, and prints it.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc Service[D], lc Performer[D], store *files.Service, what, id, defaultKind string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	switch {
	case o.File == "":
		return errors.New("a file or folder to upload is required: use -f")
	case id != "" && o.Name != "":
		return errors.New("use either an id, to upload into an existing " + what + ", or --name, to create one")
	case id == "" && o.Name == "":
		return errors.New("an id, or --name to create a new " + what + ", is required")
	case o.Add && id == "":
		return errors.New("--add requires the id of an existing " + what)
	case o.Overwrite && !o.Add:
		return errors.New("--overwrite applies only with --add")
	}
	st, err := os.Stat(o.File)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	// finish is the context of the final state: not cancelled by the interruption, so that the
	// entity leaves UPLOADING. Ctrl+C is no longer caught, so a second one quits at once.
	finish := func() (context.Context, context.CancelFunc) {
		stop()
		return context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	}

	// the entity: created, or read
	var d D
	if id == "" {
		if d, err = create(ctx, svc, defaultKind, o); err != nil {
			return err
		}
		id = d.GetID()
	} else if d, err = svc.Get(ctx, id); err != nil {
		return err
	}

	// checks before changing anything: READY content changes only with --add; the path, when set,
	// must fit the upload; with --add, existing files need --overwrite
	state := models.State(output.State(d))
	if state == models.StateReady && !o.Add {
		return fmt.Errorf("%s %s is READY: use --add to add files to its folder", what, id)
	}
	path := specPath(d)
	if err := checkTarget(path, st.IsDir(), o.Add); err != nil {
		return err
	}
	stored := 0
	if o.Add {
		if stored, err = checkExisting(ctx, store, path, o.File, st.IsDir(), o.Overwrite); err != nil {
			return err
		}
	}

	// UPLOADING, where Core assigns spec.path; an entity already UPLOADING is used as is
	if state != models.StateUploading {
		if d, err = lc.Perform(ctx, id, Action); err != nil {
			return err
		}
		if got := output.State(d); got != string(models.StateUploading) {
			return fmt.Errorf("%s %s is %s after the upload action, expected UPLOADING", what, id, got)
		}
	}
	fail := func(cause error) error {
		fctx, cancel := finish()
		defer cancel()
		if _, err := patchStatus(fctx, svc, d, map[string]any{"state": models.StateError, "message": cause.Error()}); err != nil {
			return fmt.Errorf("%w (setting ERROR failed too: %v)", cause, err)
		}
		return cause
	}
	path = specPath(d)
	if path == "" {
		return fail(errors.New("Core assigned no spec.path on UPLOADING"))
	}
	if err := checkTarget(path, st.IsDir(), o.Add); err != nil {
		return fail(err)
	}

	written, err := store.Upload(ctx, o.File, path, &files.Options{Overwrite: !o.Add || o.Overwrite, Progress: o.Progress})
	if err != nil {
		switch {
		case ctx.Err() != nil:
			return fail(fmt.Errorf("upload to %s interrupted after writing %d file(s): %w", path, len(written), ctx.Err()))
		case errors.Is(err, files.ErrExists):
			err = fmt.Errorf("%w; use --overwrite to replace them", err)
		}
		return fail(fmt.Errorf("upload to %s: %w", path, err))
	}

	// READY with status.files: a cache, written only complete and within maxStatusFiles,
	// otherwise empty; never partial. With --add, merged into the files listed.
	list, err := toMaps(written)
	if err != nil {
		return err
	}
	complete := true
	if o.Add {
		listed, _ := status(d)["files"].([]any)
		switch {
		case len(listed) > 0:
			list = mergeFiles(listed, list)
		case stored > 0:
			complete = false // the folder has files no list describes
		}
	}
	statusFiles := []any{}
	if complete && len(list) <= maxStatusFiles {
		statusFiles = list
	}
	// a message from an earlier failure no longer applies: null removes it
	fctx, cancel := finish()
	defer cancel()
	ready, err := patchStatus(fctx, svc, d, map[string]any{"state": models.StateReady, "files": statusFiles, "message": nil})
	if err != nil {
		return fmt.Errorf("files uploaded to %s, but setting READY failed: %w", path, err)
	}
	return output.Write(w, f, ready, func(w io.Writer) error {
		return output.Done(w, what, ready, fmt.Sprintf("uploaded %d files to %s", len(written), path))
	})
}

// create creates the entity named o.Name, in CREATED.
func create[D any](ctx context.Context, svc Service[D], defaultKind string, o Options) (D, error) {
	kind := o.Kind
	if kind == "" {
		kind = defaultKind
	}
	m := map[string]any{"name": o.Name, "kind": kind, "project": o.Project}
	if o.ProducedBy != "" {
		m["metadata"] = map[string]any{
			"relationships": []any{map[string]any{"type": "produced_by", "dest": o.ProducedBy}},
		}
	}
	dto, err := input.Convert[D](m)
	if err != nil {
		var zero D
		return zero, err
	}
	return svc.Create(ctx, dto)
}

// patchStatus merges fields into the status of d; a nil value removes a field.
func patchStatus[D models.WithBase](ctx context.Context, svc Service[D], d D, fields map[string]any) (D, error) {
	dto, err := input.Convert[D](map[string]any{
		"id": d.GetID(), "name": d.GetName(), "kind": d.GetKind(), "project": d.GetProject(),
		"status": fields,
	})
	if err != nil {
		return d, err
	}
	return svc.Patch(ctx, d.GetID(), dto, false)
}

func specPath(d any) string {
	if s, ok := d.(models.WithSpec); ok {
		p, _ := s.GetSpec()["path"].(string)
		return p
	}
	return ""
}

func status(d any) map[string]any {
	if s, ok := d.(models.WithStatus); ok {
		return s.GetStatus()
	}
	return nil
}

// checkTarget validates spec.path for an upload: when set it must be s3; a folder, or adding
// files, needs a folder path (ending with "/"); adding files needs the path set.
func checkTarget(path string, folder, add bool) error {
	if path == "" {
		if add {
			return errors.New("spec.path is not set: there is no folder to add files to")
		}
		return nil
	}
	p, err := files.ParsePath(path)
	if err != nil {
		return fmt.Errorf("spec.path: %w", err)
	}
	switch {
	case p.Scheme != "s3":
		return fmt.Errorf("spec.path %s: only s3 paths can be uploaded to", path)
	case p.IsFolder():
		return nil
	case add:
		return fmt.Errorf("spec.path %s is a file, not a folder: files can be added only to a folder", path)
	case folder:
		return fmt.Errorf("spec.path %s is a file, not a folder: cannot upload a folder into it", path)
	}
	return nil
}

// checkExisting fails when files to upload already exist in the folder path, unless overwrite.
// It returns the number of files in the folder.
func checkExisting(ctx context.Context, store *files.Service, path, local string, folder, overwrite bool) (int, error) {
	stored, err := store.List(ctx, path)
	if err != nil {
		return 0, fmt.Errorf("list %s: %w", path, err)
	}
	if overwrite {
		return len(stored), nil
	}
	present := make(map[string]bool, len(stored))
	for _, f := range stored {
		present[f.Path] = true
	}
	names, err := localNames(local, folder)
	if err != nil {
		return 0, err
	}
	var existing []string
	for _, n := range names {
		if present[n] {
			existing = append(existing, n)
		}
	}
	if len(existing) > 0 {
		return 0, fmt.Errorf("%w; use --overwrite to replace them", &files.ExistsError{Target: path, Names: existing})
	}
	return len(stored), nil
}

// localNames returns the names files get in a folder: the name of a file, or the relative paths
// of the regular files in a folder.
func localNames(local string, folder bool) ([]string, error) {
	if !folder {
		return []string{filepath.Base(local)}, nil
	}
	var names []string
	err := filepath.WalkDir(local, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(local, p)
		names = append(names, filepath.ToSlash(rel))
		return err
	})
	return names, err
}

// mergeFiles merges added into the listed files by path: the same path replaces, new paths are
// appended.
func mergeFiles(listed, added []any) []any {
	out := make([]any, 0, len(listed)+len(added))
	index := map[string]int{}
	for _, item := range append(listed, added...) {
		m, _ := item.(map[string]any)
		p, _ := m["path"].(string)
		if i, ok := index[p]; ok {
			out[i] = item
			continue
		}
		index[p] = len(out)
		out = append(out, item)
	}
	return out
}

// toMaps converts the written files to the JSON objects of status.files.
func toMaps(written []files.FileInfo) ([]any, error) {
	b, err := json.Marshal(written)
	if err != nil {
		return nil, err
	}
	var out []any
	return out, json.Unmarshal(b, &out)
}

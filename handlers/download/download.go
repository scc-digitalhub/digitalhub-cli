// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package download is what `dhcli download <entity>` does for any entity with files (artifacts,
// dataitems, models): write the files at the entity's path to a local file or folder.
package download

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"dhcli/handlers/get"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

// Options are the flags every download command takes.
type Options struct {
	Project string
	// Name downloads the latest version with that name, instead of an id.
	Name string
	// Destination is the local file or folder; by default the file, or a folder with the name of
	// the entity's folder, in the current folder.
	Destination string
	// Overwrite replaces local files that exist.
	Overwrite bool
	Output    string
	// Progress, when set, receives the progress of the transfer.
	Progress func(files.Progress)
}

// File is a file downloaded.
type File struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Path     string `json:"path"`
}

// Run downloads the files of the entity with id, or of the latest version named o.Name, and
// prints the local files written.
func Run[D models.WithBase](ctx context.Context, w io.Writer, svc get.Getter[D], store *files.Service, what, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	d, err := get.Find(ctx, svc, id, o.Name)
	if err != nil {
		return err
	}
	var path string
	if s, ok := any(d).(models.WithSpec); ok {
		path, _ = s.GetSpec()["path"].(string)
	}
	if path == "" {
		return fmt.Errorf("%s %s has no spec.path: there are no files to download", what, d.GetID())
	}
	p, err := files.ParsePath(path)
	if err != nil {
		return err
	}
	// the name of a file in a folder is checked by the SDK, the one of a single file is not: on
	// Windows a backslash, %5C in a URL, leads out of the destination
	if name := p.Name(); !p.IsFolder() && (strings.ContainsAny(name, `/\`) || !filepath.IsLocal(name)) {
		return fmt.Errorf("%s %s: %q in spec.path is no name for a file", what, d.GetID(), name)
	}
	dest := o.Destination
	if dest == "" {
		dest = "."
		if p.IsFolder() {
			dest = p.Name()
		}
	}

	written, err := store.Download(ctx, path, dest, &files.Options{Overwrite: o.Overwrite, Progress: o.Progress})
	if errors.Is(err, files.ErrExists) {
		err = fmt.Errorf("%w; use --overwrite to replace them", err)
	}
	if err != nil {
		return err
	}

	out := make([]File, 0, len(written))
	for _, local := range written {
		file := File{Filename: filepath.Base(local), Path: local}
		if st, err := os.Stat(local); err == nil {
			file.Size = st.Size()
		}
		out = append(out, file)
	}
	return output.Write(w, f, out, func(w io.Writer) error {
		for _, file := range out {
			if _, err := fmt.Fprintln(w, file.Path); err != nil {
				return err
			}
		}
		return nil
	})
}

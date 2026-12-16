// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package source puts the code of a function or a workflow where Core finds it, as the Python SDK
// does: spec.source.source may be a local path in a definition, which only the machine dhcli runs
// on can read.
//
//   - a file of code is written into spec.source.base64, and source keeps its path, or only its
//     name when it is not below the current folder: Core writes the code there in the container;
//   - a folder is zipped and uploaded to the default store, and source becomes its zip+s3:// path;
//   - a .zip file is uploaded the same way;
//   - the files in client_src and server_src of spec.fab_source (flower-app) are written into
//     clientbase64 and serverbase64;
//   - a URL (git+https, http, https, zip+http, zip+https, s3, zip+s3, store) is left as it is: Core
//     fetches it.
package source

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dhcli/input"
	"dhcli/keys"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

// language is the language of a kind of function or workflow, and the extensions of its files.
type language struct {
	name       string
	extensions []string
	// handler is set when the code needs an entry point.
	handler bool
}

var (
	python = []language{{"python", []string{".py"}, true}}
	ray    = []language{{"python", []string{".py"}, false}}
	dbt    = []language{{"sql", []string{".sql"}, false}, {"python", []string{".py"}, false}}
	yaml   = []language{{"yaml", []string{".yaml", ".yml"}, false}}
)

// languages are the languages of the kinds whose spec has a source, the default first. A kind not
// listed here takes any file, and its language is left to the definition (container).
var languages = map[string][]language{
	"python":        python,
	"hydra":         python,
	"guardrail":     python,
	"openinference": python,
	"ray":           ray,
	"hera":          python,
	"kfp":           python,
	"dbt":           dbt,
	"servicegraph":  yaml,
}

// Target is the entity the source belongs to, which names the path of an uploaded archive.
type Target struct {
	Entity, Kind, Project, Name string
	// ID is set by Prepare when an upload needs it and it is empty.
	ID string
}

// Store is where archives are uploaded.
type Store struct {
	// Default returns the URI of the default store, e.g. s3://datalake.
	Default func(ctx context.Context) (string, error)
	// Files returns the service to upload with.
	Files func(ctx context.Context) (*files.Service, error)
	// Resolve, when set, is asked for every local path before it is read, and returns the one to
	// read instead, or an error when it may not be.
	Resolve func(path string) (string, error)
}

// private are the names of files and folders known to hold credentials. Keys of Git remotes may be
// in .git/config, and the settings of agents may hold tokens.
var private = []string{
	keys.IniName, ".envrc", ".netrc", "_netrc", ".npmrc", ".pypirc", ".git", ".git-credentials", ".ssh", "id_rsa", "id_ecdsa", "id_ed25519",
	".aws", ".azure", ".kube", ".docker", ".gnupg", ".mcp.json", ".claude",
}

// Private reports whether a file or folder called name is known to hold credentials: it is left
// out of archives, and never sent for an agent. Any .env.* is. Case does not count: on many systems
// .ENV is .env.
func Private(name string) bool {
	name = strings.ToLower(name)
	return name == ".env" || strings.HasPrefix(name, ".env.") || slices.Contains(private, name)
}

func (s Store) resolve(path string) (string, error) {
	if s.Resolve == nil {
		return path, nil
	}
	return s.Resolve(path)
}

// Local returns the local path in spec.source.source, and false when there is none to read: no
// source, a URL, or code already in base64.
func Local(spec map[string]any) (string, bool) {
	src, _ := spec["source"].(map[string]any)
	path, _ := src["source"].(string)
	code, _ := src["base64"].(string)
	if path == "" || code != "" {
		return "", false
	}
	if scheme, rest, ok := strings.Cut(path, "://"); ok {
		return rest, strings.EqualFold(scheme, "file")
	}
	return path, true
}

// Prepare replaces a local path in spec.source with what Core can use, and completes the source:
// the language, when missing, is the one of the file or of the kind. It changes spec.
func Prepare(ctx context.Context, spec map[string]any, t *Target, store Store) error {
	if t.Kind == flowerApp {
		return prepareFlower(spec, store)
	}
	given, ok := Local(spec)
	if !ok {
		if src, _ := spec["source"].(map[string]any); src["source"] != nil || src["base64"] != nil {
			if known := languages[t.Kind]; len(known) > 0 {
				path, _ := src["source"].(string)
				return complete(src, languageOf(known, path))
			}
		}
		return nil
	}
	path, err := store.resolve(given)
	if err != nil {
		return fmt.Errorf("spec.source.source: %w", err)
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("spec.source.source: %s does not exist", path)
	}
	if err != nil {
		return fmt.Errorf("spec.source.source: %w", err)
	}
	src := spec["source"].(map[string]any)
	known := languages[t.Kind]
	ext := strings.ToLower(filepath.Ext(path))

	lang := language{}
	if len(known) > 0 {
		lang = known[0]
		if l, _ := src["lang"].(string); l != "" {
			if i := slices.IndexFunc(known, func(k language) bool { return k.name == l }); i >= 0 {
				lang = known[i]
			}
		}
	}

	if info.IsDir() || ext == ".zip" {
		if err := complete(src, lang); err != nil {
			return err
		}
		archive, err := upload(ctx, path, info.IsDir(), t, store)
		if err != nil {
			return err
		}
		src["source"] = archive
		return nil
	}

	if len(known) > 0 {
		i := slices.IndexFunc(known, func(l language) bool { return slices.Contains(l.extensions, ext) })
		if i < 0 {
			var accepted []string
			for _, l := range known {
				accepted = append(accepted, l.extensions...)
			}
			return fmt.Errorf("spec.source.source: %s can not be the source of a %s %s: use a %s file, a folder or a .zip file", path, t.Kind, t.Entity, strings.Join(accepted, " or "))
		}
		lang = known[i]
	}
	if err := complete(src, lang); err != nil {
		return err
	}
	code, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("spec.source.source: %w", err)
	}
	if given = filepath.Clean(given); !filepath.IsLocal(given) {
		given = filepath.Base(given)
	}
	src["source"] = filepath.ToSlash(given)
	src["base64"] = base64.StdEncoding.EncodeToString(code)
	return nil
}

// languageOf returns the language of the file at path, the first one when its extension tells none.
func languageOf(known []language, path string) language {
	ext := strings.ToLower(filepath.Ext(path))
	if i := slices.IndexFunc(known, func(l language) bool { return slices.Contains(l.extensions, ext) }); i >= 0 {
		return known[i]
	}
	return known[0]
}

// complete sets the language of src when missing, and requires the handler when lang does.
func complete(src map[string]any, lang language) error {
	if l, _ := src["lang"].(string); l == "" && lang.name != "" {
		src["lang"] = lang.name
	}
	if h, _ := src["handler"].(string); h == "" && lang.handler {
		return errors.New("spec.source.handler is required: the function in the code to run")
	}
	return nil
}

// upload uploads the .zip file at path, or the folder at path as one, and returns its path with
// the zip+ scheme.
func upload(ctx context.Context, path string, folder bool, t *Target, store Store) (string, error) {
	name := filepath.Base(path)
	if folder {
		dir, err := os.MkdirTemp("", "dhcli-source-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		name = "archive.zip"
		archive := filepath.Join(dir, name)
		if err := zipFolder(path, archive); err != nil {
			return "", fmt.Errorf("zip %s: %w", path, err)
		}
		path = archive
	}
	if t.ID == "" {
		id, err := input.NewID()
		if err != nil {
			return "", err
		}
		t.ID = id
	}
	base, err := store.Default(ctx)
	if err != nil {
		return "", err
	}
	svc, err := store.Files(ctx)
	if err != nil {
		return "", err
	}
	dst := strings.Join([]string{strings.TrimRight(base, "/"), t.Project, t.Entity, t.Name, t.ID, name}, "/")
	if _, err := svc.Upload(ctx, path, dst, nil); err != nil {
		return "", fmt.Errorf("upload the source to %s: %w", dst, err)
	}
	return "zip+" + dst, nil
}

// zipFolder writes the files of folder into a new archive. Symbolic links are skipped, as in
// uploads, and so are what is Private and virtual
// environments.
func zipFolder(folder, archive string) (err error) {
	out, err := os.Create(archive)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	z := zip.NewWriter(out)
	defer func() { err = errors.Join(err, z.Close()) }()

	if folder, err = filepath.EvalSymlinks(folder); err != nil {
		return err
	}
	count := 0
	err = filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != folder && (Private(d.Name()) || d.Name() == ".venv") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		w, err := z.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		count++
		_, err = io.Copy(w, f)
		return err
	})
	if err == nil && count == 0 {
		return errors.New("the folder has no files")
	}
	return err
}

// flowerApp is the kind of function whose code is in spec.fab_source: two applications, or a
// repository with both.
const flowerApp = "flower-app"

// flowerFiles are the local files spec.fab_source may name, as the arguments of the Python SDK, and
// the fields Core has for their code.
var flowerFiles = [][2]string{{"client_src", "clientbase64"}, {"server_src", "serverbase64"}}

// prepareFlower is Prepare for the code of a Flower application.
func prepareFlower(spec map[string]any, store Store) error {
	fab, _ := spec["fab_source"].(map[string]any)
	if s, _ := fab["source"].(string); s != "" && !strings.HasPrefix(s, "git+") {
		return fmt.Errorf("spec.fab_source.source: %s is no Git repository (git+https://...): name local files with client_src and server_src", s)
	}
	for _, f := range flowerFiles {
		given, _ := fab[f[0]].(string)
		if given == "" {
			continue
		}
		path, err := store.resolve(given)
		if err == nil && strings.ToLower(filepath.Ext(path)) != ".py" {
			err = fmt.Errorf("%s is not a .py file", given)
		}
		var code []byte
		if err == nil {
			code, err = os.ReadFile(path)
		}
		if err != nil {
			return fmt.Errorf("spec.fab_source.%s: %w", f[0], err)
		}
		delete(fab, f[0])
		fab[f[1]] = base64.StdEncoding.EncodeToString(code)
	}
	return nil
}

// Unread returns a local path in spec that only Prepare reads: what updates a function refuses it.
func Unread(spec map[string]any) (string, bool) {
	fab, _ := spec["fab_source"].(map[string]any)
	for _, f := range flowerFiles {
		if path, _ := fab[f[0]].(string); path != "" {
			return path, true
		}
	}
	return Local(spec)
}

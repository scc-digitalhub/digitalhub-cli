// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dhcli/handlers/source"
)

// directories are the only folders, with what is below them, that the tools read and write files
// in.
type directories []string

// Directories resolves the folders given. MCP's own way for a client to tell them, roots, is
// deprecated since protocol version 2026-07-28.
func Directories(paths []string) ([]string, error) {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		real, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, err
		}
		if st, err := os.Stat(real); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s is not a folder", p)
		}
		out = append(out, real)
	}
	return out, nil
}

// resolve returns the path to use for path, with symbolic links followed: path must be absolute
// and, once they are, inside one of the folders. It may not exist yet. Only what it returns may be
// opened: path itself can lead elsewhere.
func (d directories) resolve(path string) (string, error) {
	if len(d) == 0 {
		return "", errors.New("this server has no access to local files: it must be started with --dir <folder>")
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("the path must be absolute, got %q", path)
	}
	if slices.Contains(strings.FieldsFunc(path, isSeparator), "..") {
		return "", fmt.Errorf("the path must not contain \"..\", got %q", path)
	}
	real, err := realPath(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	if len(d.below(real)) > 0 {
		return real, nil
	}
	return "", fmt.Errorf("%s is outside the folders this server may use: %s", path, strings.Join(d, ", "))
}

// below returns the elements of path, resolved, below each of the folders it is in: one folder may
// be inside another.
func (d directories) below(path string) [][]string {
	var out [][]string
	for _, dir := range d {
		if rel, err := filepath.Rel(dir, path); err == nil && filepath.IsLocal(rel) {
			out = append(out, strings.Split(filepath.ToSlash(rel), "/"))
		}
	}
	return out
}

func isSeparator(r rune) bool { return r == '/' || r == filepath.Separator }

// code is resolve for the code of a function. The archive of a folder leaves out what is private
// (see source.Private), so only a path that is private itself is refused.
func (d directories) code(path string) (string, error) {
	real, err := d.resolve(path)
	if err != nil {
		return "", err
	}
	for _, elements := range d.below(real) {
		if slices.ContainsFunc(elements, source.Private) {
			return "", fmt.Errorf("%s may hold credentials: it is not sent", path)
		}
	}
	return real, nil
}

// readable is code for an upload, which sends all that is in a folder: none of it may be private.
func (d directories) readable(path string) (string, error) {
	real, err := d.code(path)
	if err != nil {
		return "", err
	}
	err = filepath.WalkDir(real, func(p string, e fs.DirEntry, err error) error {
		if err == nil && source.Private(e.Name()) {
			err = fmt.Errorf("%s may hold credentials: upload a folder without it", p)
		}
		return err
	})
	return real, err
}

// harmless are the hidden files that change nothing for who works in their folder.
var harmless = []string{".gitattributes", ".gitignore", ".gitkeep", ".keep", ".ds_store"}

// agentFiles are the files with instructions for agents that are not hidden.
var agentFiles = []string{"agents.md", "agents.override.md", "claude.md", "claude.local.md", "gemini.md"}

// obeyed reports whether a file or folder called name may change what programs do in the folder it
// is in: the settings, hooks and instructions of agents, editors, Git and dhcli are hidden, but for
// a few.
func obeyed(name string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(name, ".") && name != "." && !slices.Contains(harmless, name) ||
		slices.Contains(agentFiles, name) || strings.HasSuffix(name, ".code-workspace")
}

// writable refuses to write what is obeyed: the names of downloaded files are chosen by whoever
// made the entity.
func (d directories) writable(path string) error {
	in := d.below(path)
	if len(in) == 0 {
		return fmt.Errorf("%s is outside the folders this server may use", path)
	}
	for _, elements := range in {
		if slices.ContainsFunc(elements, obeyed) {
			return fmt.Errorf("%s could change how a workspace or its agents work: nothing was written. The user can get it with dhcli download", path)
		}
	}
	return nil
}

// realPath follows the symbolic links in path, as far as it exists.
func realPath(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return real, err
	}
	// a link to nothing exists itself: what is written through it would go where it points
	if _, err := os.Lstat(path); err == nil {
		return "", fmt.Errorf("%s is a broken link", path)
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path, nil
	}
	real, err = realPath(parent)
	return filepath.Join(real, filepath.Base(path)), err
}

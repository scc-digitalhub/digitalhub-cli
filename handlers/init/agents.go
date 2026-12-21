// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dhcli/keys"
	"dhcli/templates"

	"github.com/spf13/viper"
)

const agentDocsBase = "https://raw.githubusercontent.com/scc-digitalhub/docs"

var coreVersionPattern = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)(?:\.([0-9]+)[A-Za-z0-9.+-]*)?$`)

type agentWorkspace struct {
	root           string
	version        string
	branch         string
	docsURL        string
	templateSource templates.SourceInfo
	overwrite      bool
	files          map[string]string
}

// installAgentWorkspace fetches the connected Core version and installs
// the latest agent templates (falling back to embedded templates if offline)
// in the current working directory. It returns the paths to ignore in .gitignore.
func installAgentWorkspace(overwrite bool) ([]string, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("resolve agent workspace: %w", err)
	}
	agent, err := prepareAgentWorkspace(
		&http.Client{Timeout: 30 * time.Second},
		viper.GetString(keys.DhCoreEndpoint), root, overwrite,
	)
	if err != nil {
		return nil, fmt.Errorf("prepare agent workspace: %w", err)
	}
	if err := agent.install(); err != nil {
		return nil, fmt.Errorf("install agent workspace: %w", err)
	}
	fmt.Printf("Agent templates source: %s\n", agent.templateSource)
	log.Printf("Agent workspace installed in %s (Core %s), knowledge pinned to %s/knowledge", agent.root, agent.version, agent.docsURL)
	return agent.ignorePaths(), nil
}

// ignorePaths returns the installed paths to ignore: the agent files, the whole agent-neutral
// skills directory, and only the installed skill directories under .claude/skills, which may hold
// the user's own skills.
func (w *agentWorkspace) ignorePaths() []string {
	paths := []string{"AGENTS.md", "CLAUDE.md", templates.AgentSkillsDir}
	seen := make(map[string]bool)
	for _, path := range w.paths() {
		rest, ok := strings.CutPrefix(path, templates.ClaudeSkillsDir+"/")
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(rest, "/")
		if !seen[name] {
			seen[name] = true
			paths = append(paths, templates.ClaudeSkillsDir+"/"+name)
		}
	}
	return paths
}

// docsBranches returns the docs branches that may hold the knowledge of a Core version,
// most specific first: the patch branches from the Core patch down to 1, then the
// major.minor branch (Core 0.16.2 gives 0.16.2, 0.16.1, 0.16).
func docsBranches(version string) ([]string, error) {
	match := coreVersionPattern.FindStringSubmatch(strings.TrimSpace(version))
	if match == nil {
		return nil, fmt.Errorf("invalid or missing Core version %q; cannot select a docs branch", version)
	}
	minor := match[1] + "." + match[2]
	branches := []string{}
	if match[3] != "" {
		patch, err := strconv.Atoi(match[3])
		if err != nil {
			return nil, fmt.Errorf("invalid Core version %q: %w", version, err)
		}
		for p := patch; p >= 1; p-- {
			branches = append(branches, minor+"."+strconv.Itoa(p))
		}
	}
	return append(branches, minor), nil
}

// docsBranch selects the first docs branch whose knowledge base exists, probing
// <base>/<branch>/knowledge/llms.txt. The major.minor branch is the last candidate and
// is used without a probe, so an unreachable docs host keeps the previous behavior.
func docsBranch(client *http.Client, base, version string) (string, error) {
	branches, err := docsBranches(version)
	if err != nil {
		return "", err
	}
	for _, branch := range branches[:len(branches)-1] {
		if knowledgeExists(client, base+"/"+branch) {
			return branch, nil
		}
	}
	return branches[len(branches)-1], nil
}

func knowledgeExists(client *http.Client, docsURL string) bool {
	resp, err := client.Head(docsURL + "/knowledge/llms.txt")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func fetchCoreConfiguration(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: %s", url, resp.Status)
	}
	const maxSize = 8 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", url, err)
	}
	if len(body) == 0 || len(body) > maxSize {
		return nil, fmt.Errorf("fetch %s: empty response or exceeds %d bytes", url, maxSize)
	}
	return body, nil
}

func prepareAgentWorkspace(client *http.Client, endpoint, root string, overwrite bool) (*agentWorkspace, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("Core endpoint is missing; register and select an environment first")
	}
	body, err := fetchCoreConfiguration(client, strings.TrimRight(endpoint, "/")+"/.well-known/configuration")
	if err != nil {
		return nil, err
	}
	var config struct {
		Version string `json:"dhcore_version"`
	}
	if err := json.Unmarshal(body, &config); err != nil {
		return nil, fmt.Errorf("decode Core configuration: %w", err)
	}
	branch, err := docsBranch(client, agentDocsBase, config.Version)
	if err != nil {
		return nil, err
	}
	docsURL := agentDocsBase + "/" + branch
	files, sourceInfo, err := templates.RenderLatest(client, docsURL)
	if err != nil {
		return nil, fmt.Errorf("render agent templates: %w", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve agent workspace: %w", err)
	}
	workspace := &agentWorkspace{
		root:           root,
		version:        config.Version,
		branch:         branch,
		docsURL:        docsURL,
		templateSource: sourceInfo,
		overwrite:      overwrite,
		files:          files,
	}
	if _, err := workspace.pendingFiles(); err != nil {
		return nil, err
	}
	return workspace, nil
}

func (w *agentWorkspace) paths() []string {
	paths := make([]string, 0, len(w.files))
	for path := range w.files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func (w *agentWorkspace) pendingFiles() ([]string, error) {
	var pending []string
	for _, path := range w.paths() {
		relative := filepath.FromSlash(path)
		if !filepath.IsLocal(relative) || filepath.Clean(relative) == "." {
			return nil, fmt.Errorf("agent destination is not a local file path: %s", path)
		}
		target := filepath.Join(w.root, relative)
		for parent := filepath.Dir(target); parent != w.root; parent = filepath.Dir(parent) {
			info, err := os.Lstat(parent)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("agent destination is not a regular directory: %s", parent)
			}
		}
		info, err := os.Lstat(target)
		if os.IsNotExist(err) {
			pending = append(pending, path)
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("agent destination is not a regular file: %s", target)
		}
		if w.templateSource.Kind != "remote" {
			continue
		}
		content, err := os.ReadFile(target)
		if err != nil {
			return nil, err
		}
		if string(content) == w.files[path] {
			continue
		}
		if !w.overwrite {
			return nil, fmt.Errorf("refusing to overwrite existing agent file %s; pass --overwrite to update it", target)
		}
		pending = append(pending, path)
	}
	return pending, nil
}

func (w *agentWorkspace) install() (err error) {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return fmt.Errorf("open agent workspace: %w", err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close agent workspace: %w", closeErr))
		}
	}()
	pending, err := w.pendingFiles()
	if err != nil {
		return err
	}
	var createdFiles, createdDirs []string
	updatedFiles := make(map[string][]byte)
	defer func() {
		if err == nil {
			return
		}
		for target, prev := range updatedFiles {
			if restoreErr := writeRootFile(root, target, prev); restoreErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback updated agent file: %w", restoreErr))
			}
		}
		for i := len(createdFiles) - 1; i >= 0; i-- {
			if removeErr := root.Remove(createdFiles[i]); removeErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback agent file: %w", removeErr))
			}
		}
		for i := len(createdDirs) - 1; i >= 0; i-- {
			if removeErr := root.Remove(createdDirs[i]); removeErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback agent directory: %w", removeErr))
			}
		}
	}()
	for _, path := range pending {
		target := filepath.FromSlash(path)
		var missing []string
		for parent := filepath.Dir(target); parent != "."; parent = filepath.Dir(parent) {
			if _, statErr := root.Lstat(parent); os.IsNotExist(statErr) {
				missing = append(missing, parent)
			} else if statErr != nil {
				return fmt.Errorf("inspect agent directory: %w", statErr)
			} else {
				break
			}
		}
		for i := len(missing) - 1; i >= 0; i-- {
			if err := root.Mkdir(missing[i], 0755); err != nil {
				return fmt.Errorf("create agent directory: %w", err)
			}
			createdDirs = append(createdDirs, missing[i])
		}

		var file *os.File
		if !w.overwrite || w.templateSource.Kind != "remote" {
			file, err = root.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
			if err != nil {
				if os.IsExist(err) {
					return fmt.Errorf("refusing to overwrite existing agent file %s; pass --overwrite to update it", filepath.Join(w.root, target))
				}
				return fmt.Errorf("create agent file %s: %w", target, err)
			}
			createdFiles = append(createdFiles, target)
		} else if info, statErr := root.Lstat(target); os.IsNotExist(statErr) {
			file, err = root.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
			if err != nil {
				return fmt.Errorf("create agent file %s: %w", target, err)
			}
			createdFiles = append(createdFiles, target)
		} else if statErr != nil {
			return fmt.Errorf("inspect agent file %s: %w", target, statErr)
		} else if !info.Mode().IsRegular() {
			return fmt.Errorf("agent destination is not a regular file: %s", target)
		} else {
			prev, readErr := readRootFile(root, target)
			if readErr != nil {
				return fmt.Errorf("read existing agent file %s: %w", target, readErr)
			}
			updatedFiles[target] = prev
			file, err = root.OpenFile(target, os.O_WRONLY|os.O_TRUNC, 0644)
			if err != nil {
				return fmt.Errorf("update agent file %s: %w", target, err)
			}
		}
		_, writeErr := file.WriteString(w.files[path])
		closeErr := file.Close()
		if writeErr != nil {
			return fmt.Errorf("write agent file %s: %w", target, writeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close agent file %s: %w", target, closeErr)
		}
	}
	return nil
}

func readRootFile(root *os.Root, target string) ([]byte, error) {
	f, err := root.Open(target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func writeRootFile(root *os.Root, target string, data []byte) error {
	f, err := root.OpenFile(target, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	return errors.Join(writeErr, closeErr)
}

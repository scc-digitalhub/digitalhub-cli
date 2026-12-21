// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
)

const (
	// knowledgeBase serves the knowledge base of each docs version as <base>/<version>/knowledge.tar.gz,
	// the archive Core builds into its MCP server for docs_search and docs_get.
	knowledgeBase = "https://scc-digitalhub.github.io/docs"
	// knowledgeDir is where the knowledge base goes in the workspace. It belongs to dhcli: each
	// install replaces it whole.
	knowledgeDir = ".agents/knowledge"
	// knowledgeBackup holds the previous knowledge base while a new one is installed.
	knowledgeBackup = ".agents/.knowledge-previous"

	maxKnowledgeFile  = 4 << 20
	maxKnowledgeTotal = 32 << 20
)

// fetchKnowledge downloads the knowledge base of a docs version and returns its files by workspace
// path, under knowledgeDir. Only Markdown and text files under the archive's knowledge/ folder are kept.
func fetchKnowledge(client *http.Client, url string) (map[string]string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: %s", url, resp.Status)
	}
	gz, err := gzip.NewReader(io.LimitReader(resp.Body, maxKnowledgeTotal))
	if err != nil {
		return nil, fmt.Errorf("decompress %s: %w", url, err)
	}
	defer gz.Close()

	files := make(map[string]string)
	total := 0
	pages := 0
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", url, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		rel, ok := knowledgeRelPath(hdr.Name)
		if !ok {
			continue
		}
		if hdr.Size > maxKnowledgeFile {
			return nil, fmt.Errorf("knowledge file %s exceeds %d bytes", rel, maxKnowledgeFile)
		}
		content, err := io.ReadAll(io.LimitReader(tr, maxKnowledgeFile+1))
		if err != nil {
			return nil, fmt.Errorf("read knowledge file %s: %w", rel, err)
		}
		if total += len(content); total > maxKnowledgeTotal {
			return nil, fmt.Errorf("knowledge base exceeds %d bytes", maxKnowledgeTotal)
		}
		files[knowledgeDir+"/"+rel] = string(content)
		if strings.HasSuffix(rel, ".md") {
			pages++
		}
	}
	if pages == 0 {
		return nil, fmt.Errorf("%s has no knowledge pages", url)
	}
	return files, nil
}

// knowledgeRelPath returns the path of an archive entry within knowledge/, for a Markdown or text
// file that stays inside it.
func knowledgeRelPath(name string) (string, bool) {
	if strings.Contains(name, `\`) {
		return "", false
	}
	rel, ok := strings.CutPrefix(path.Clean(strings.TrimPrefix(name, "./")), "knowledge/")
	if !ok || rel == "" || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	switch path.Ext(rel) {
	case ".md", ".txt":
		return rel, true
	}
	return "", false
}

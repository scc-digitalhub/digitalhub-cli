// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"dhcli/handlers/utils"
	"dhcli/keys"

	"github.com/spf13/viper"
)

// mcpConfigName is the MCP client configuration in the workspace root, read by Claude Code and
// VS Code among others.
const mcpConfigName = ".mcp.json"

var safeShellWord = regexp.MustCompile(`^[A-Za-z0-9_./:@%+=-]+$`)

// mcpServer is an HTTP server entry of an MCP client configuration.
type mcpServer struct {
	Type          string            `json:"type"`
	URL           string            `json:"url"`
	Headers       map[string]string `json:"headers,omitempty"`
	HeadersHelper string            `json:"headersHelper,omitempty"`
	// OAuthClientID is the Core's public client, for the clients that sign in themselves once
	// the token expires (VS Code Copilot): Core has no dynamic client registration.
	OAuthClientID string `json:"oauthClientId,omitempty"`
}

// writeMCPConfig adds the Core MCP server to the MCP client configuration at path, named after
// the Core, with the current access token as its Authorization header and a headers helper that
// prints a renewed one (`dhcli credentials -p mcp -o json`) for the clients that run it, and the
// Core's public OAuth client for the clients that sign in themselves (oauthClientId). It
// reports whether it wrote the file: when the Core publishes no MCP endpoint, the step is an
// error if required, otherwise it is skipped.
func writeMCPConfig(path, env string, overwrite, required bool) (bool, error) {
	utils.EnsureEnvironmentKeys(keys.DhCoreMcpEndpoint, keys.DhCoreClientId)
	url := viper.GetString(keys.DhCoreMcpEndpoint)
	if url == "" {
		if required {
			return false, errors.New("the Core does not publish an MCP endpoint")
		}
		log.Println("Skipping the MCP configuration: the Core does not publish an MCP endpoint.")
		return false, nil
	}
	if err := utils.CheckCredentials(); err != nil {
		return false, err
	}

	name := viper.GetString(keys.DhCoreName)
	if name == "" {
		name = env
	}
	if name == "" {
		return false, errors.New("the Core has no name; register and select an environment first")
	}
	server := mcpServer{Type: "http", URL: url, OAuthClientID: viper.GetString(keys.DhCoreClientId)}
	if token := viper.GetString(keys.DhCoreAccessToken); token != "" {
		server.Headers = map[string]string{"Authorization": "Bearer " + token}
		server.HeadersHelper = headersHelper(env)
	}
	return true, mergeMCPServer(path, name, server, overwrite)
}

// headersHelper returns the command that prints the Authorization header of the environment.
func headersHelper(env string) string {
	exe := "dhcli"
	if _, err := exec.LookPath(exe); err != nil {
		if self, err := os.Executable(); err == nil {
			exe = self
		}
	}
	cmd := shellQuote(exe) + " credentials"
	if env != "" {
		cmd += " -e " + shellQuote(env)
	}
	return cmd + " -p mcp -o json"
}

// shellQuote quotes s for a POSIX shell when needed.
func shellQuote(s string) string {
	if safeShellWord.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// mergeMCPServer sets the server name in the mcpServers object of the JSON file at path, keeping
// every other entry. An existing server of that name is replaced only with overwrite. The file is
// written with owner-only permissions, as it holds a token.
func mergeMCPServer(path, name string, server any, overwrite bool) error {
	config := map[string]json.RawMessage{}
	servers := map[string]json.RawMessage{}
	info, err := os.Lstat(path)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return fmt.Errorf("refusing to replace non-regular file %s", path)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(content, &config); err != nil || config == nil {
			return fmt.Errorf("cannot parse %s as a JSON object; file left unchanged", path)
		}
		if raw, ok := config["mcpServers"]; ok {
			if err := json.Unmarshal(raw, &servers); err != nil || servers == nil {
				return fmt.Errorf("mcpServers in %s is not a JSON object; file left unchanged", path)
			}
		}
		if _, exists := servers[name]; exists && !overwrite {
			return fmt.Errorf("refusing to replace the MCP server %q in %s; pass --overwrite to update it", name, path)
		}
	case !os.IsNotExist(err):
		return fmt.Errorf("inspect %s: %w", path, err)
	}

	raw, err := json.Marshal(server)
	if err != nil {
		return err
	}
	servers[name] = raw
	if config["mcpServers"], err = json.Marshal(servers); err != nil {
		return err
	}
	content, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".dhcli-mcp-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(append(content, '\n')); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

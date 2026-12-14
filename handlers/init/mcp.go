// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
)

// mcpConfigName is the file MCP clients, such as Claude Code, read a project's servers from.
const mcpConfigName = ".mcp.json"

// serverName is the name the dhcli MCP server is registered with.
const serverName = "dhcli"

// registerMCPServer registers the dhcli MCP server for environment in the project's .mcp.json,
// read-only, keeping what else the file holds. A dhcli server registered differently is replaced
// only with overwrite: the user may have given it other arguments.
func registerMCPServer(w io.Writer, environment string, overwrite bool) error {
	args := []any{"mcp"}
	if environment != "" {
		args = append(args, "-e", environment)
	}
	server := map[string]any{"command": "dhcli", "args": args}

	config := map[string]any{}
	mode := os.FileMode(0o644)
	var data []byte
	info, err := os.Lstat(mcpConfigName)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	case !info.Mode().IsRegular():
		return errors.New("the existing one is not a regular file")
	default:
		if data, err = os.ReadFile(mcpConfigName); err != nil {
			return err
		}
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("the existing file is not valid: %w", err)
		}
		mode = info.Mode().Perm()
	}
	servers, ok := config["mcpServers"].(map[string]any)
	if !ok {
		if config["mcpServers"] != nil {
			return errors.New("the existing file is not valid: mcpServers is not an object")
		}
		servers = map[string]any{}
		config["mcpServers"] = servers
	}
	if old, ok := servers[serverName]; ok && !reflect.DeepEqual(old, any(server)) && !overwrite {
		fmt.Fprintf(w, "The dhcli MCP server is already registered in %s: kept as it is; pass --overwrite to replace it.\n", mcpConfigName)
		return nil
	}
	servers[serverName] = server

	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(config); err != nil {
		return err
	}
	if !bytes.Equal(out.Bytes(), data) {
		if err := os.WriteFile(mcpConfigName, out.Bytes(), mode); err != nil {
			return err
		}
	}
	fmt.Fprintf(w, "The dhcli MCP server is registered in %s, read-only. To let the agent create, change and run things, add \"--allow-write\" to its args.\n", mcpConfigName)
	return nil
}

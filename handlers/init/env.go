// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package initialize is `dhcli init`: prepare a workspace for the environment: its
// configuration, a Python virtual environment with the SDK, and files for coding agents.
package initialize

import (
	"dhcli/environment"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"dhcli/handlers/utils"

	"github.com/subosito/gotenv"
)

var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func exportEnvFile(path string, overwrite bool) error {
	utils.CheckUpdateEnvironment()
	if err := utils.CheckCredentials(); err != nil {
		return err
	}
	entries := environment.ConfigEntries("", "")
	for name, value := range environment.CredentialEntries("", "") {
		entries[name] = value
	}
	if len(entries) == 0 {
		return fmt.Errorf("no configuration or credentials found; register and select an environment first")
	}
	return writeEnvFile(path, entries, overwrite)
}

func writeEnvFile(path string, entries map[string]string, overwrite bool) error {
	merged := gotenv.Env{}
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("refusing to replace non-regular env file %s", path)
		}
		if !overwrite {
			return fmt.Errorf("refusing to overwrite existing env file %s; pass --overwrite to update it", path)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read env file: %w", err)
		}
		merged, err = gotenv.StrictParse(strings.NewReader(string(content)))
		if err != nil {
			return fmt.Errorf("cannot parse %s as dotenv; file left unchanged", path)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect env file: %w", err)
	}
	for name, value := range entries {
		merged[strings.ToUpper(name)] = value
	}
	names := make([]string, 0, len(merged))
	for name, value := range merged {
		if !envNamePattern.MatchString(name) {
			return fmt.Errorf("configuration contains an invalid shell variable name")
		}
		if strings.ContainsRune(value, 0) {
			return fmt.Errorf("configuration contains a NUL byte in %s", name)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	var content strings.Builder
	escape := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`", "\n", `\n`, "\r", `\r`)
	for _, name := range names {
		fmt.Fprintf(&content, "%s=\"%s\"\n", name, escape.Replace(merged[name]))
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".dhcli-env-*")
	if err != nil {
		return fmt.Errorf("create private env file: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.WriteString(content.String()); err != nil {
		file.Close()
		return fmt.Errorf("write env file: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync env file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close env file: %w", err)
	}
	if !overwrite {
		if err := os.Link(file.Name(), path); err != nil {
			if os.IsExist(err) {
				return fmt.Errorf("refusing to overwrite existing env file %s; pass --overwrite to update it", path)
			}
			return fmt.Errorf("publish env file: %w", err)
		}
		return nil
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace env file: %w", err)
	}
	return nil
}

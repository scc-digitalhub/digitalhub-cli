// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"sigs.k8s.io/yaml"
)

// PrintShort writes a short, human-readable summary of a single resource.
// If src is a paginated list, the first element is printed.
func PrintShort(w io.Writer, src []byte) error {
	var m map[string]interface{}
	if err := json.Unmarshal(src, &m); err != nil {
		return err
	}

	m, err := GetFirstIfList(m)
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "%-12s %v\n", "Name:", m["name"])

	if status, ok := m["status"].(map[string]interface{}); ok {
		fmt.Fprintf(w, "%-12s %v\n", "State:", status["state"])
	}

	fmt.Fprintf(w, "%-12s %v\n", "Kind:", m["kind"])
	fmt.Fprintf(w, "%-12s %v\n", "ID:", m["id"])
	fmt.Fprintf(w, "%-12s %v\n", "Key:", m["key"])

	if meta, ok := m["metadata"].(map[string]interface{}); ok {
		fmt.Fprintf(w, "%-12s %v\n", "Created on:", meta["created"])
		fmt.Fprintf(w, "%-12s %v\n", "Created by:", meta["created_by"])
		fmt.Fprintf(w, "%-12s %v\n", "Updated on:", meta["updated"])
		fmt.Fprintf(w, "%-12s %v\n", "Updated by:", meta["updated_by"])
	}

	return nil
}

// PrintJSON writes a single resource as JSON, pretty-printed unless pretty is false.
// When id is empty, src is treated as a paginated list and its first element is printed.
func PrintJSON(w io.Writer, id string, src []byte, pretty ...bool) error {
	var jsonData []byte = src
	if id == "" {
		var m map[string]interface{}
		if err := json.Unmarshal(src, &m); err != nil {
			return err
		}

		first, err := GetFirstIfList(m)
		if err != nil {
			return err
		}

		out, err := json.Marshal(first)
		if err != nil {
			return err
		}
		jsonData = out
	}

	wantPretty := len(pretty) == 0 || pretty[0]
	if wantPretty {
		var buf bytes.Buffer
		if err := json.Indent(&buf, jsonData, "", "    "); err != nil {
			return err
		}
		fmt.Fprintln(w, buf.String())
	} else {
		fmt.Fprintln(w, string(jsonData))
	}
	return nil
}

// PrintYAML writes a single resource as YAML.
// When id is empty, src is treated as a paginated list and its first element is printed.
func PrintYAML(w io.Writer, id string, src []byte) error {
	var yamlData []byte

	if id == "" {
		var m map[string]interface{}
		if err := json.Unmarshal(src, &m); err != nil {
			return err
		}

		first, err := GetFirstIfList(m)
		if err != nil {
			return err
		}

		out, err := yaml.Marshal(first)
		if err != nil {
			return err
		}

		yamlData = out
	} else {
		out, err := yaml.JSONToYAML(src)
		if err != nil {
			return err
		}
		yamlData = out
	}

	fmt.Fprintln(w, string(yamlData))
	return nil
}

// PrintShortList writes resources as an aligned table.
func PrintShortList(w io.Writer, resources []interface{}) {
	// Create tabwriter with proper spacing
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)

	// Print header
	fmt.Fprintln(tw, "NAME\tID\tKIND\tUPDATED\tSTATE\tLABELS")

	for _, ri := range resources {
		m := ri.(map[string]interface{})
		name := fmt.Sprintf("%v", m["name"])
		id := fmt.Sprintf("%v", m["id"])
		kind := fmt.Sprintf("%v", m["kind"])

		updated := ""
		labels := ""
		if md, ok := m["metadata"].(map[string]interface{}); ok {
			if u, ok := md["updated"].(string); ok {
				updated = u
			}
			if lb, ok := md["labels"].([]interface{}); ok {
				strs := []string{}
				for _, v := range lb {
					strs = append(strs, fmt.Sprint(v))
				}
				labels = strings.Join(strs, ", ")
			}
		}

		state := ""
		if st, ok := m["status"].(map[string]interface{}); ok {
			if s, ok := st["state"].(string); ok {
				state = s
			}
		}

		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", name, id, kind, updated, state, labels)
	}

	tw.Flush()
}

// PrintJSONList writes resources as a pretty-printed JSON array.
func PrintJSONList(w io.Writer, resources []interface{}) error {
	out, err := json.MarshalIndent(resources, "", "    ")
	if err != nil {
		return fmt.Errorf("error serializing JSON: %w", err)
	}
	fmt.Fprintln(w, string(out))
	return nil
}

// PrintYAMLList writes resources as a YAML sequence.
func PrintYAMLList(w io.Writer, resources []interface{}) error {
	out, err := yaml.Marshal(resources)
	if err != nil {
		return fmt.Errorf("error serializing YAML: %w", err)
	}
	fmt.Fprintln(w, string(out))
	return nil
}

// FprintCommentForYaml writes the "with parameters" comment that precedes YAML output.
func FprintCommentForYaml(w io.Writer, args ...string) {
	var parts []string
	for _, s := range args {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) > 0 {
		fmt.Fprintf(w, "#   with parameters: %v\n", strings.Join(parts, " "))
	}
}

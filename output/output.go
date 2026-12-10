// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package output prints what commands return: as short human-readable text, JSON or YAML.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"sigs.k8s.io/yaml"
)

// Format is an output format.
type Format string

const (
	Short Format = "short"
	JSON  Format = "json"
	YAML  Format = "yaml"
)

// FormatUsage describes the formats for a flag.
const FormatUsage = "output format (short, json, yaml)"

// ParseFormat parses a format name; empty means Short.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(s) {
	case "", "short":
		return Short, nil
	case "json":
		return JSON, nil
	case "yaml", "yml":
		return YAML, nil
	default:
		return "", fmt.Errorf("unknown output format %q: use short, json or yaml", s)
	}
}

// Write prints v as JSON or YAML, or calls short for the Short format.
func Write(w io.Writer, f Format, v any, short func(io.Writer) error) error {
	switch f {
	case JSON:
		return WriteJSON(w, v)
	case YAML:
		return WriteYAML(w, v)
	default:
		return short(w)
	}
}

// WriteJSON prints v as indented JSON.
func WriteJSON(w io.Writer, v any) error {
	data, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

// WriteYAML prints v as YAML.
func WriteYAML(w io.Writer, v any) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// Table prints rows aligned in columns under header.
func Table(w io.Writer, header []string, rows [][]string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, strings.Join(header, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	return tw.Flush()
}

// Fields prints label/value pairs, one per line, with aligned values.
func Fields(w io.Writer, pairs ...[2]string) error {
	width := 0
	for _, p := range pairs {
		width = max(width, len(p[0])+1)
	}
	for _, p := range pairs {
		if _, err := fmt.Fprintf(w, "%-*s %s\n", width, p[0]+":", p[1]); err != nil {
			return err
		}
	}
	return nil
}

// Variables prints entries as KEY=value lines, sorted, or a notice when there are none.
func Variables(w io.Writer, entries map[string]string) error {
	if len(entries) == 0 {
		_, err := fmt.Fprintln(w, "No entries found.")
		return err
	}
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, err := fmt.Fprintf(w, "%s=%s\n", strings.ToUpper(k), entries[k]); err != nil {
			return err
		}
	}
	return nil
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package input reads what commands take from files and from the user.
package input

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"sigs.k8s.io/yaml"
)

// Object returns a copy of obj when it is set, otherwise the object in the file at path, otherwise
// nil. Callers that are not commands, such as the MCP server, pass the object itself.
func Object(path string, obj map[string]any) (map[string]any, error) {
	if obj != nil {
		return Convert[map[string]any](obj) // a deep copy: callers change what they get
	}
	if path == "" {
		return nil, nil
	}
	return ReadObject(path)
}

// ReadObject reads a YAML or JSON file holding one object.
func ReadObject(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data, err = yaml.YAMLToJSON(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var m map[string]any
	if err := Decode(data, &m); err != nil || m == nil {
		return nil, fmt.Errorf("%s: the file must hold one object", path)
	}
	return m, nil
}

// Convert turns an object, or a DTO, into D through JSON.
func Convert[D any](v any) (D, error) {
	var d D
	data, err := json.Marshal(v)
	if err != nil {
		return d, err
	}
	err = Decode(data, &d)
	return d, err
}

// Decode decodes JSON into v, keeping the numbers of objects as they are written: as float64, an
// integer of more than 15 digits would change.
func Decode(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return dec.Decode(v)
}

// NewID returns a random id, as Core and the Python SDK make them: the 32 hex digits of a UUID.
func NewID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80 // version 4
	return hex.EncodeToString(b), nil
}

// Confirm asks question on w and reads the answer from r: empty or y is yes, n is no.
func Confirm(r io.Reader, w io.Writer, question string) (bool, error) {
	in := bufio.NewReader(r)
	for {
		fmt.Fprintf(w, "%s [Y/n] ", question)
		line, err := in.ReadString('\n')
		if err != nil && (!errors.Is(err, io.EOF) || line == "") {
			return false, fmt.Errorf("reading the answer: %w", err)
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "", "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		fmt.Fprintln(w, "Please answer y or n.")
	}
}

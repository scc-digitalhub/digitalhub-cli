// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// Field is a row of a schema: a property, by its path from the schema's root.
type Field struct {
	// Field is the path: name, parent.name, list[].name for the items of an array, map.*.name
	// for the values of a map.
	Field    string
	Type     string
	Required string
	Default  string
	Values   string
	Title    string
}

// Decode decodes a JSON Schema.
func Decode(data []byte) (*jsonschema.Schema, error) {
	var root jsonschema.Schema
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("invalid JSON Schema: %w", err)
	}
	return &root, nil
}

// Fields returns the fields of root, depth first, sorted by name at each level. A $ref is
// followed when it points into the root's $defs (or definitions), the only form Core writes. A
// definition met again while it is being expanded is not expanded: its name is the type.
func Fields(root *jsonschema.Schema) []Field {
	w := walker{root: root, open: map[string]bool{}}
	w.object("", root)
	return w.out
}

type walker struct {
	root *jsonschema.Schema
	// open holds the definitions being expanded, against cycles.
	open map[string]bool
	out  []Field
}

// object adds the properties of s, merged with those of its allOf parts.
func (w *walker) object(prefix string, s *jsonschema.Schema) {
	props := map[string]*jsonschema.Schema{}
	required := map[string]bool{}
	for _, part := range append([]*jsonschema.Schema{s}, s.AllOf...) {
		w.with(part, func(part *jsonschema.Schema) {
			for name, p := range part.Properties {
				props[name] = p
			}
			for _, name := range part.Required {
				required[name] = true
			}
		})
	}
	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		w.property(prefix+name, props[name], required[name])
	}
}

// property adds the row of p and the rows of what it contains. Title and default are read on p
// first: a $ref keeps the ones set next to it.
func (w *walker) property(path string, p *jsonschema.Schema, required bool) {
	f := Field{Field: path, Type: w.typeOf(p)}
	if required {
		f.Required = "yes"
	}
	expanded := w.with(p, func(t *jsonschema.Schema) {
		f.Title = first(p.Title, t.Title)
		f.Default = value(first(string(p.Default), string(t.Default)))
		f.Values = values(t)
		w.out = append(w.out, f)
		switch {
		case hasFields(t):
			w.object(path+".", t)
		case t.Items != nil:
			w.with(t.Items, func(items *jsonschema.Schema) {
				if hasFields(items) {
					w.object(path+"[].", items)
				}
			})
		case isMap(t):
			w.with(t.AdditionalProperties, func(v *jsonschema.Schema) {
				if hasFields(v) {
					w.object(path+".*.", v)
				}
			})
		}
	})
	if !expanded {
		f.Title = p.Title
		w.out = append(w.out, f)
	}
}

// typeOf names the type of s: []T for arrays, map[string]T for maps, a|b for alternatives, the
// definition's name for a definition being expanded, any when the schema says nothing.
func (w *walker) typeOf(s *jsonschema.Schema) string {
	out := ""
	if !w.with(s, func(t *jsonschema.Schema) { out = w.typeOfResolved(t) }) {
		out = s.Ref[strings.LastIndex(s.Ref, "/")+1:]
	}
	return out
}

func (w *walker) typeOfResolved(s *jsonschema.Schema) string {
	if s.Ref != "" {
		return s.Ref // outside the root's definitions
	}
	types := s.Types
	if s.Type != "" {
		types = []string{s.Type}
	}
	if len(types) == 0 {
		var alt []string
		for _, a := range append(s.OneOf, s.AnyOf...) {
			alt = append(alt, w.typeOf(a))
		}
		if len(alt) == 0 {
			return "any"
		}
		return strings.Join(alt, "|")
	}
	out := make([]string, 0, len(types))
	for _, t := range types {
		switch {
		case t == "array" && s.Items != nil:
			t = "[]" + w.typeOf(s.Items)
		case t == "object" && isMap(s):
			t = "map[string]" + w.typeOf(s.AdditionalProperties)
		}
		out = append(out, t)
	}
	return strings.Join(out, "|")
}

// with calls f with s, followed through its $ref into the root's definitions; a $ref it cannot
// follow is passed as it is. It reports false, without calling f, when s refers to a definition
// already being expanded.
func (w *walker) with(s *jsonschema.Schema, f func(*jsonschema.Schema)) bool {
	name, def := w.lookup(s)
	if def == nil {
		f(s)
		return true
	}
	if w.open[name] {
		return false
	}
	w.open[name] = true
	defer delete(w.open, name)
	return w.with(def, f)
}

func (w *walker) lookup(s *jsonschema.Schema) (string, *jsonschema.Schema) {
	if s.Ref == "" {
		return "", nil
	}
	if name, ok := strings.CutPrefix(s.Ref, "#/$defs/"); ok && w.root.Defs[name] != nil {
		return s.Ref, w.root.Defs[name]
	}
	if name, ok := strings.CutPrefix(s.Ref, "#/definitions/"); ok && w.root.Definitions[name] != nil {
		return s.Ref, w.root.Definitions[name]
	}
	return "", nil
}

// hasFields reports whether s declares properties, itself or in its allOf parts.
func hasFields(s *jsonschema.Schema) bool { return len(s.Properties) > 0 || len(s.AllOf) > 0 }

// isMap reports whether s is an object whose values are described by additionalProperties
// (not false), with no properties of its own.
func isMap(s *jsonschema.Schema) bool {
	ap := s.AdditionalProperties
	return len(s.Properties) == 0 && ap != nil && ap.Not == nil
}

// values lists the values s allows: its const, or its enum.
func values(s *jsonschema.Schema) string {
	if s.Const != nil {
		return text(*s.Const)
	}
	out := make([]string, 0, len(s.Enum))
	for _, v := range s.Enum {
		out = append(out, text(v))
	}
	return strings.Join(out, ", ")
}

// value prints a raw JSON value as text: strings without quotes.
func value(raw string) string {
	if raw == "" {
		return ""
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return raw
	}
	return text(v)
}

func text(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

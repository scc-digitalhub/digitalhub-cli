// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"os"
	"slices"
	"testing"
)

// The fixtures in testdata are schemas as Core exports them (schemas/specs in digitalhub-core).
func TestFields(t *testing.T) {
	cyclic := `{
		"$defs": {"Node": {"type": "object", "properties": {
			"name": {"type": "string"},
			"children": {"type": "array", "items": {"$ref": "#/$defs/Node"}}
		}}},
		"type": "object",
		"required": ["root"],
		"properties": {
			"root": {"$ref": "#/$defs/Node", "title": "Root"},
			"labels": {"type": "object", "additionalProperties": {"type": "string"}},
			"size": {"oneOf": [{"type": "integer"}, {"type": "string"}], "default": 1}
		}
	}`
	for _, tc := range []struct {
		name, file, schema string
		want               []Field
	}{
		{
			name: "function python: $ref, enum, default, required",
			file: "function-python.json",
			want: []Field{
				{"base_image", "string", "", "", "", "fields.container.baseImage.title"},
				{"image", "string", "", "", "", "fields.container.image.title"},
				{"python_version", "string", "yes", "", "PYTHON3_10, PYTHON3_11, PYTHON3_12, PYTHON3_13, PYTHON3_14", "fields.python.version.title"},
				{"requirements", "[]string", "", "", "", "fields.python.requirements.title"},
				{"source", "object", "yes", "", "", "fields.sourceCode.title"},
				{"source.base64", "string", "", "", "", "fields.sourceCode.base64.title"},
				{"source.handler", "string", "", "", "", "fields.sourceCode.handler.title"},
				{"source.init_function", "string", "", "", "", "fields.sourceCode.init_function.title"},
				{"source.lang", "string", "", "python", "python", "fields.sourceCode.lang.title"},
				{"source.source", "string", "", "", "", "fields.sourceCode.source.title"},
			},
		},
		{
			name: "extension run-initializer: array of objects, plain title",
			file: "extension-run-initializer.json",
			want: []Field{
				{"files", "[]object", "", "", "", "Files"},
				{"files[].destination", "string", "", "", "", "fields.destination.title"},
				{"files[].source", "string", "yes", "", "", "fields.source.title"},
			},
		},
		{
			name:   "cycle, map, oneOf",
			schema: cyclic,
			want: []Field{
				{"labels", "map[string]string", "", "", "", ""},
				{"root", "object", "yes", "", "", "Root"},
				{"root.children", "[]Node", "", "", "", ""},
				{"root.name", "string", "", "", "", ""},
				{"size", "integer|string", "", "1", "", ""},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.schema)
			if tc.file != "" {
				var err error
				if data, err = os.ReadFile("testdata/" + tc.file); err != nil {
					t.Fatal(err)
				}
			}
			root, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if got := Fields(root); !slices.Equal(got, tc.want) {
				t.Errorf("got\n%v\nwant\n%v", got, tc.want)
			}
		})
	}
}

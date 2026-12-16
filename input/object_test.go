// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package input

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestObject(t *testing.T) {
	obj := map[string]any{"name": "a", "spec": map[string]any{"x": 1}}
	got, err := Object("ignored.yaml", obj)
	if err != nil || got["name"] != "a" {
		t.Fatalf("object: %v %v", got, err)
	}
	got["spec"].(map[string]any)["x"] = 2
	if obj["spec"].(map[string]any)["x"] != 1 {
		t.Error("changing the result changed the object given")
	}

	file := filepath.Join(t.TempDir(), "a.yaml")
	if err := os.WriteFile(file, []byte("name: fromfile\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Object(file, nil); err != nil || got["name"] != "fromfile" {
		t.Errorf("file: %v %v", got, err)
	}
	if got, err := Object("", nil); err != nil || got != nil {
		t.Errorf("neither: %v %v", got, err)
	}
}

// TestNumbersAreKept checks that a number is kept as it is written, in a file and in a DTO.
func TestNumbersAreKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.yaml")
	_ = os.WriteFile(path, []byte("spec:\n  id: 1234567890123456789\n  x: 0.1\n"), 0o600)
	m, err := ReadObject(path)
	if err != nil {
		t.Fatal(err)
	}
	d, err := Convert[struct{ Spec map[string]any }](m)
	if err != nil {
		t.Fatal(err)
	}
	if out, _ := json.Marshal(d.Spec); string(out) != `{"id":1234567890123456789,"x":0.1}` {
		t.Errorf("%s", out)
	}
}

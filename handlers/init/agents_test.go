// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestDocsBranches(t *testing.T) {
	cases := map[string][]string{
		"0.16":         {"0.16"},
		"0.16.0":       {"0.16"},
		"0.16.1":       {"0.16.1", "0.16"},
		"v0.16.3":      {"0.16.3", "0.16.2", "0.16.1", "0.16"},
		"0.17.1-beta2": {"0.17.1", "0.17"},
	}
	for version, want := range cases {
		got, err := docsBranches(version)
		if err != nil {
			t.Fatalf("docsBranches(%q): %v", version, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("docsBranches(%q) = %v, want %v", version, got, want)
		}
	}
	if _, err := docsBranches("latest"); err == nil {
		t.Error("docsBranches(\"latest\") should fail")
	}
}

func TestDocsBranchProbesPatchBranches(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/0.16.1/knowledge/llms.txt" {
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	cases := map[string]string{
		"0.16.3": "0.16.1", // no knowledge on 0.16.3 and 0.16.2
		"0.16.1": "0.16.1",
		"0.16.0": "0.16",
		"0.17.2": "0.17", // no patch branch: the minor branch, unprobed
	}
	for version, want := range cases {
		got, err := docsBranch(server.Client(), server.URL, version)
		if err != nil {
			t.Fatalf("docsBranch(%q): %v", version, err)
		}
		if got != want {
			t.Errorf("docsBranch(%q) = %q, want %q", version, got, want)
		}
	}
}

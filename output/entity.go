// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// ListHeader is the header of Row.
var ListHeader = []string{"NAME", "ID", "KIND", "UPDATED", "STATE", "LABELS"}

// Row describes a DTO in one table row, under ListHeader.
func Row(d models.WithBase) []string {
	return []string{d.GetName(), d.GetID(), d.GetKind(), Meta(d, "updated"), State(d), strings.Join(Labels(d), ", ")}
}

// Describe prints the main fields of a DTO, then extra fields, aligned with them.
func Describe(w io.Writer, d models.WithBase, extra ...[2]string) error {
	pairs := [][2]string{{"Name", d.GetName()}}
	if s, ok := d.(models.WithStatus); ok {
		pairs = append(pairs, [2]string{"State", string(s.State())})
	}
	pairs = append(pairs,
		[2]string{"Kind", d.GetKind()},
		[2]string{"ID", d.GetID()},
		[2]string{"Key", d.GetKey()},
	)
	if _, ok := d.(models.WithMetadata); ok {
		pairs = append(pairs,
			[2]string{"Created on", Meta(d, "created")},
			[2]string{"Created by", Meta(d, "created_by")},
			[2]string{"Updated on", Meta(d, "updated")},
			[2]string{"Updated by", Meta(d, "updated_by")},
		)
	}
	return Fields(w, append(pairs, extra...)...)
}

// Done reports the outcome of a command on a DTO: "<what> <name> (<id>): <message>", with the
// state when the DTO has one.
func Done(w io.Writer, what string, d models.WithBase, message string) error {
	line := fmt.Sprintf("%s %s (%s): %s", what, d.GetName(), d.GetID(), message)
	if s := State(d); s != "" {
		line += ", state " + s
	}
	_, err := fmt.Fprintln(w, line)
	return err
}

// State returns status.state, or "" when the DTO has no status.
func State(d any) string {
	if s, ok := d.(models.WithStatus); ok {
		return string(s.State())
	}
	return ""
}

// Meta returns a metadata field as text, or "" when missing.
func Meta(d any, key string) string {
	m, ok := d.(models.WithMetadata)
	if !ok {
		return ""
	}
	if v, ok := m.GetMetadata()[key]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

// Labels returns metadata.labels.
func Labels(d any) []string {
	m, ok := d.(models.WithMetadata)
	if !ok {
		return nil
	}
	raw, _ := m.GetMetadata()["labels"].([]any)
	labels := make([]string, 0, len(raw))
	for _, l := range raw {
		labels = append(labels, fmt.Sprint(l))
	}
	return labels
}

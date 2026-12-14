// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret

import (
	"context"
	"encoding/json"
	"io"

	"dhcli/environment"
	"dhcli/handlers/get"
	"dhcli/output"
)

// Get prints a secret, by name or id (ref) or by o.Name, and its value with showValue:
// `dhcli get secret`. In JSON and YAML the value is the top-level field "value".
func Get(ctx context.Context, env *environment.Env, w io.Writer, ref string, o get.Options, showValue bool) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	c := New(env.Core(), project)
	s, err := c.Find(ctx, ref, o.Name)
	if err != nil {
		return err
	}
	if !showValue {
		return output.Write(w, f, s, func(w io.Writer) error { return output.Describe(w, s) })
	}
	value, err := c.Value(ctx, s.Name)
	if err != nil {
		return err
	}
	withValue, err := addField(s, "value", value)
	if err != nil {
		return err
	}
	return output.Write(w, f, withValue, func(w io.Writer) error {
		return output.Describe(w, s, [2]string{"Value", value})
	})
}

// addField returns s as an object with the top-level field key set to value.
func addField(s Secret, key string, value any) (map[string]any, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	m[key] = value
	return m, nil
}

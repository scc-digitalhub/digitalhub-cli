// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret

import (
	"context"
	"errors"
	"io"

	"dhcli/environment"
	"dhcli/handlers/update"
	"dhcli/output"
)

// Update replaces a secret with the object of o.File, sets its value from v, or both:
// `dhcli update secret`. Core keeps the spec of a secret: only its metadata changes.
func Update(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, id, name string, o update.Options, v Value) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	value, set, err := v.Read(r)
	if err != nil {
		return err
	}
	if o.File == "" && !set {
		return errors.New("nothing to update: use -f for the object, or --value, --from-file or --value-stdin for the value")
	}
	c := New(env.Core(), project)
	if id, err = c.resolve(ctx, id, name); err != nil {
		return err
	}

	var s Secret
	message := "value updated"
	if o.File != "" {
		dto, err := update.Build[Secret](o, id)
		if err != nil {
			return err
		}
		if s, err = c.Update(ctx, id, dto, false); err != nil {
			return err
		}
		message = "updated"
	} else if s, err = c.Get(ctx, id); err != nil {
		return err
	}
	if set {
		if err := c.SetValue(ctx, s.Name, value); err != nil {
			return err
		}
		if o.File != "" {
			message = "updated, with its value"
		}
	}
	return output.Write(w, f, s, func(w io.Writer) error { return output.Done(w, Entity, s, message) })
}

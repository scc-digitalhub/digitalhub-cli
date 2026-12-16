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

// Update replaces a secret, by name or id (ref) or by name, with the object of o.File, sets its
// value from v, or both: `dhcli update secret`. Core keeps the spec of a secret: only its
// metadata changes.
func Update(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, ref, name string, o update.Options, v Value) error {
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
	object := o.File != "" || o.Object != nil
	if !object && !set {
		return errors.New("nothing to update: use -f for the object, or --value, --from-file or --value-stdin for the value")
	}
	c := New(env.Core(), project)
	s, err := c.Find(ctx, ref, name)
	if err != nil {
		return err
	}

	message := "value updated"
	if object {
		dto, err := update.Build[Secret](o, s.ID)
		if err != nil {
			return err
		}
		if o.KeepStatus {
			dto.Status = s.Status
		}
		if s, err = c.Update(ctx, s.ID, dto, false); err != nil {
			return err
		}
		message = "updated"
	}
	if set {
		if err := c.SetValue(ctx, s.Name, value); err != nil {
			return err
		}
		if object {
			message = "updated, with its value"
		}
	}
	return output.Write(w, f, s, func(w io.Writer) error { return output.Done(w, Entity, s, message) })
}

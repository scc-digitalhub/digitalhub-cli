// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret

import (
	"context"
	"fmt"
	"io"
	"regexp"

	"dhcli/environment"
	"dhcli/handlers/create"
)

// Create creates a secret, with its value when v gives one: `dhcli create secret`. The spec is
// set as Core expects it: the path secret://<name> and the provider.
func Create(ctx context.Context, env *environment.Env, r io.Reader, w io.Writer, o create.Options, v Value) error {
	project, err := environment.Project(o.Project)
	if err != nil {
		return err
	}
	o.Project = project
	value, set, err := v.Read(r)
	if err != nil {
		return err
	}
	dto, err := create.Build[Secret](o, DefaultKind)
	if err != nil {
		return err
	}
	if err := completeSpec(&dto); err != nil {
		return err
	}
	return create.Run(ctx, w, creator{Client: New(env.Core(), project), value: value, set: set}, Entity, dto, o)
}

// namePattern is what Core accepts in the key of a secret path (secret://<key>), narrower than the
// names of other entities: the path is built from the name.
var namePattern = regexp.MustCompile(`^[\w-]+$`)

// completeSpec checks the name and sets the path and the provider when missing. A path for another
// name is refused: values are read and stored by name.
func completeSpec(s *Secret) error {
	if !namePattern.MatchString(s.Name) {
		return fmt.Errorf("invalid secret name %q: use only letters, digits, _ and -", s.Name)
	}
	if s.Spec == nil {
		s.Spec = map[string]any{}
	}
	want := Path(s.Name)
	switch path, _ := s.Spec["path"].(string); path {
	case "":
		s.Spec["path"] = want
	case want:
	default:
		return fmt.Errorf("spec.path must be %s, not %s: values are read and stored by name", want, path)
	}
	if p, _ := s.Spec["provider"].(string); p == "" {
		s.Spec["provider"] = Provider
	}
	return nil
}

// creator creates the secret, then stores its value; when that fails, it removes the secret, so
// that no secret is left without the value asked for.
type creator struct {
	Client
	value string
	set   bool
}

func (c creator) Create(ctx context.Context, dto Secret) (Secret, error) {
	created, err := c.Client.Create(ctx, dto)
	if err != nil || !c.set {
		return created, err
	}
	if err := c.SetValue(ctx, created.Name, c.value); err != nil {
		if derr := c.Delete(ctx, created.ID); derr != nil {
			return Secret{}, fmt.Errorf("secret %s created, but storing its value failed: %w; removing it failed too: %v", created.Name, err, derr)
		}
		return Secret{}, fmt.Errorf("storing the value of secret %s failed, the secret was removed: %w", created.Name, err)
	}
	return created, nil
}

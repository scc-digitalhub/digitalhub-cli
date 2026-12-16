// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// separators would make an identifier address another resource. The SDK escapes everything else
// in path segments and query values; "." and ".." are checked apart, as escaping keeps them.
const separators = `/\`

// urlArg is a tool argument that ends up in a request URL.
type urlArg struct {
	name  string
	value string
}

// checkIdentifiers rejects any supplied value that is not a plain identifier. Empty values are
// arguments that were not supplied, and are left to the other checks.
func checkIdentifiers(args ...urlArg) error {
	for _, a := range args {
		if err := checkIdentifier(a.value); err != nil {
			return fmt.Errorf("invalid %s: %w", a.name, err)
		}
	}
	return nil
}

// checkIdentifier reports why value is unsafe, without echoing control characters back.
func checkIdentifier(value string) error {
	if value == "" {
		return nil
	}
	if value == "." || value == ".." {
		return errors.New(`must not be "." or ".."`)
	}
	for _, r := range value {
		switch {
		case unicode.IsControl(r):
			return errors.New("contains a control character")
		case strings.ContainsRune(separators, r):
			return fmt.Errorf(`contains "%c"`, r)
		}
	}
	return nil
}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package secret

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Value is where a command takes the value of a secret from: --value, --from-file or
// --value-stdin, at most one.
type Value struct {
	// Literal is the value as given on the command line, used when LiteralSet.
	Literal    string
	LiteralSet bool
	// File is read as it is.
	File string
	// Stdin reads standard input, without the trailing newline.
	Stdin bool
}

// Read returns the value and whether one was given, reading stdin for Stdin. A value can not be
// empty.
func (v Value) Read(stdin io.Reader) (string, bool, error) {
	given := 0
	for _, set := range []bool{v.LiteralSet, v.File != "", v.Stdin} {
		if set {
			given++
		}
	}
	var value string
	switch {
	case given == 0:
		return "", false, nil
	case given > 1:
		return "", false, errors.New("use only one of --value, --from-file and --value-stdin")
	case v.LiteralSet:
		value = v.Literal
	case v.File != "":
		b, err := os.ReadFile(v.File)
		if err != nil {
			return "", false, fmt.Errorf("read the value: %w", err)
		}
		value = string(b)
	default:
		if stdin == nil {
			return "", false, errors.New("no standard input to read the value from")
		}
		b, err := io.ReadAll(stdin)
		if err != nil {
			return "", false, fmt.Errorf("read the value: %w", err)
		}
		value = strings.TrimRight(string(b), "\r\n")
	}
	if value == "" {
		return "", false, errors.New("the value is empty")
	}
	return value, true, nil
}

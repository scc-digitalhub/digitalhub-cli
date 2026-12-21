// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import "testing"

func TestCoreMinorRange(t *testing.T) {
	for _, c := range []struct{ in, cur, next string }{
		{"0.16.2", "0.16", "0.17"},
		{"0.16", "0.16", "0.17"},
		{"1.9.0-SNAPSHOT", "1.9", "1.10"},
	} {
		cur, next, err := coreMinorRange(c.in)
		if err != nil || cur != c.cur || next != c.next {
			t.Errorf("coreMinorRange(%q) = %q, %q, %v; want %q, %q", c.in, cur, next, err, c.cur, c.next)
		}
	}
	for _, in := range []string{"", "0", "x.16", "0.x.1"} {
		if _, _, err := coreMinorRange(in); err == nil {
			t.Errorf("coreMinorRange(%q) succeeded, want error", in)
		}
	}
}

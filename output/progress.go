// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"fmt"
	"io"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

// Progress returns a callback that reports a transfer on w (stderr). live redraws one line in
// place, for a terminal; verbose keeps a line per file transferred. Without either it reports
// nothing.
func Progress(w io.Writer, live, verbose bool) func(files.Progress) {
	if !live && !verbose {
		return nil
	}
	return func(p files.Progress) {
		line := fmt.Sprintf("[%d/%d] %s  %s", p.Index, p.Count, p.Name, transferred(p.Bytes, p.Size))
		if p.Count > 1 && p.TotalSize > 0 {
			line += fmt.Sprintf("  (total %s)", transferred(p.TotalBytes, p.TotalSize))
		}
		switch {
		case live && p.FileDone && (verbose || p.Index == p.Count):
			// keep the line of a file when verbose; clear the last one otherwise
			if verbose {
				fmt.Fprintf(w, "\r\033[K%s\n", line)
			} else {
				fmt.Fprint(w, "\r\033[K")
			}
		case live:
			fmt.Fprintf(w, "\r\033[K%s", line)
		case p.FileDone:
			fmt.Fprintln(w, line)
		}
	}
}

// transferred formats bytes of size, with the percentage when size is known.
func transferred(bytes, size int64) string {
	if size < 0 {
		return Bytes(bytes)
	}
	pct := 100
	if size > 0 {
		pct = int(bytes * 100 / size)
	}
	return fmt.Sprintf("%s / %s %3d%%", Bytes(bytes), Bytes(size), pct)
}

// Bytes formats n bytes with a binary unit: 512 B, 1.5 KiB, 3.2 GiB.
func Bytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit && exp < 5; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

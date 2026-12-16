// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package get

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"time"

	"dhcli/handlers/metrics"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/extensions"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/filesinfo"
	entitymetrics "github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/metrics"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/relationships"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

// Extra names data of an entity that get prints instead of the entity. Each is also the flag that
// asks for it.
type Extra string

const (
	Relationships   Extra = "relationships"
	Metrics         Extra = "metrics"
	ResourceMetrics Extra = "resource-metrics"
	Extensions      Extra = "extensions"
	FilesInfo       Extra = "files-info"
	// Labels are read from the entity itself (metadata.labels), not from a service.
	Labels Extra = "labels"
)

// Usage is the help of the flag of each extra data.
var Usage = map[Extra]string{
	Relationships:   "print the relationships of the entity instead of the entity",
	Metrics:         "print the metrics logged for the entity instead of the entity",
	ResourceMetrics: "print the resource usage (CPU, memory...) instead of the entity",
	Extensions:      "print the extensions of the entity instead of the entity",
	FilesInfo:       "print the info of the entity's files instead of the entity",
	Labels:          "print the labels of the entity instead of the entity",
}

// Services read the extra data of an entity; a nil service means the entity has no such data.
type Services struct {
	Relationships   *relationships.Service
	Metrics         *entitymetrics.Service
	ResourceMetrics *resourcemetrics.Service
	Extensions      *extensions.Service
	FilesInfo       *filesinfo.Service
}

// write reads the extra data e of the entity with id and prints it.
func (x Services) write(ctx context.Context, w io.Writer, f output.Format, e Extra, id string) error {
	none := fmt.Errorf("this entity has no %s", e)
	switch e {
	case Relationships:
		if x.Relationships == nil {
			return none
		}
		rels, err := x.Relationships.List(ctx, id)
		if err != nil {
			return err
		}
		return output.Write(w, f, rels, func(w io.Writer) error {
			rows := make([][]string, len(rels))
			for i, r := range rels {
				rows[i] = []string{r.Type, r.Source, r.Dest}
			}
			return output.Table(w, []string{"TYPE", "SOURCE", "DEST"}, rows)
		})
	case Metrics:
		if x.Metrics == nil {
			return none
		}
		m, err := x.Metrics.Get(ctx, id, nil)
		if err != nil {
			return err
		}
		return output.Write(w, f, m, func(w io.Writer) error { return metricsTable(w, m) })
	case ResourceMetrics:
		if x.ResourceMetrics == nil {
			return none
		}
		m, err := x.ResourceMetrics.Get(ctx, id)
		if err != nil {
			return err
		}
		return output.Write(w, f, m, func(w io.Writer) error { return metrics.Short(w, m) })
	case Extensions:
		if x.Extensions == nil {
			return none
		}
		exts, err := x.Extensions.List(ctx, id)
		if err != nil {
			return err
		}
		return output.Write(w, f, exts, func(w io.Writer) error {
			rows := make([][]string, len(exts))
			for i, e := range exts {
				rows[i] = output.Row(e)
			}
			return output.Table(w, output.ListHeader, rows)
		})
	case FilesInfo:
		if x.FilesInfo == nil {
			return none
		}
		infos, err := x.FilesInfo.ListAll(ctx, id)
		if err != nil {
			return err
		}
		return output.Write(w, f, infos, func(w io.Writer) error { return filesTable(w, infos) })
	}
	return fmt.Errorf("unknown extra data %q", e)
}

// writeLabels prints the labels of d, one per line.
func writeLabels(w io.Writer, f output.Format, d any) error {
	labels := output.Labels(d)
	return output.Write(w, f, labels, func(w io.Writer) error {
		for _, l := range labels {
			if _, err := fmt.Fprintln(w, l); err != nil {
				return err
			}
		}
		return nil
	})
}

// metricsTable prints one row per metric, by name: its last value and how many values it has.
func metricsTable(w io.Writer, m map[string]entitymetrics.Value) error {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	slices.Sort(names)
	rows := make([][]string, len(names))
	for i, n := range names {
		last, count := lastValue(m[n])
		rows[i] = []string{n, last, strconv.Itoa(count)}
	}
	return output.Table(w, []string{"NAME", "LAST", "VALUES"}, rows)
}

// lastValue returns the last value of v, formatted, and its number of values.
func lastValue(v entitymetrics.Value) (string, int) {
	num := func(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }
	switch {
	case v.Number != nil:
		return num(*v.Number), 1
	case v.Point != nil:
		return num(v.Point.Value), 1
	case len(v.Numbers) > 0:
		return num(v.Numbers[len(v.Numbers)-1]), len(v.Numbers)
	case len(v.Points) > 0:
		return num(v.Points[len(v.Points)-1].Value), len(v.Points)
	}
	return "", 0
}

func filesTable(w io.Writer, infos []files.FileInfo) error {
	rows := make([][]string, len(infos))
	for i, fi := range infos {
		modified := ""
		if !fi.LastModified.IsZero() {
			modified = fi.LastModified.Local().Format(time.DateTime)
		}
		rows[i] = []string{fi.Path, output.Bytes(fi.Size), fi.ContentType, modified}
	}
	return output.Table(w, []string{"PATH", "SIZE", "CONTENT TYPE", "MODIFIED"}, rows)
}

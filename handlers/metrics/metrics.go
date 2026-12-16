// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package metrics is what `dhcli metrics` does for the instance and any entity with resource
// metrics (projects, runs): print the resources used, once or following them.
package metrics

import (
	"context"
	"fmt"
	"io"
	"math"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"dhcli/environment"
	"dhcli/output"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

// DefaultInterval is how often followed metrics are read again.
const DefaultInterval = 15 * time.Second

// Options are the flags every metrics command takes.
type Options struct {
	Project string
	Output  string
	// Follow reads the metrics again every Interval until interrupted, redrawing the screen.
	Follow   bool
	Interval time.Duration
}

// Getter reads resource metrics: a resource metrics service.
type Getter interface {
	Get(ctx context.Context, id string) (resourcemetrics.ResourceMetrics, error)
}

// Instance prints the metrics of the whole instance: `dhcli metrics`.
func Instance(ctx context.Context, env *environment.Env, w io.Writer, o Options) error {
	return Run(ctx, w, resourcemetrics.New(env.Core(), ""), "Instance: "+env.Name(), "", o)
}

// Run prints the metrics of id, or of the base of svc when id is empty, under title.
func Run(ctx context.Context, w io.Writer, svc Getter, title, id string, o Options) error {
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	interval := o.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}

	for {
		m, err := svc.Get(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		err = output.Write(w, f, m, func(w io.Writer) error {
			header := title
			if o.Follow {
				fmt.Fprint(w, "\033[2J\033[H") // redraw, as watch does
				header += fmt.Sprintf("\nUpdated: %s  (every %s)", time.Now().Format("15:04:05"), interval)
			}
			fmt.Fprintf(w, "%s\n\n", header)
			return Short(w, m)
		})
		if err != nil || !o.Follow {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}
}

// Short prints one line per metric: its summary, avg first, or its last sample.
func Short(w io.Writer, m resourcemetrics.ResourceMetrics) error {
	if len(m.Metrics) == 0 {
		_, err := fmt.Fprintln(w, "No metrics available.")
		return err
	}
	width := 0
	for _, x := range m.Metrics {
		width = max(width, len(x.Name))
	}
	for _, x := range m.Metrics {
		var parts []string
		for _, s := range x.Summary {
			part := s.Name + "=" + Format(x.Name, s.Value, x.Unit)
			if s.Name == "avg" {
				parts = append([]string{part}, parts...)
			} else {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 && len(x.Metrics) > 0 {
			parts = append(parts, "last="+Format(x.Name, x.Metrics[len(x.Metrics)-1].Value, x.Unit))
		}
		if len(parts) == 0 {
			parts = []string{"(no data)"}
		}
		if _, err := fmt.Fprintf(w, "%-*s : %s\n", width, x.Name, strings.Join(parts, "  ")); err != nil {
			return err
		}
	}
	return nil
}

// Unit returns the unit of the metric called name when Core gives none, "" when it is not known: cpu
// metrics are in nanocores and memory or disk ones in bytes.
func Unit(name string) string {
	switch name := strings.ToLower(name); {
	case strings.Contains(name, "cpu"):
		return "n"
	case strings.Contains(name, "memory"), strings.Contains(name, "disk"):
		return "bytes"
	}
	return ""
}

// Format formats a value by its unit, as the console does; without a unit, by the one of Unit.
func Format(name string, value float64, unit string) string {
	if unit == "" {
		unit = Unit(name)
	}
	switch unit {
	case "n": // nanocores, as millicores or cores
		return cores(math.Floor(value * 1000))
	case "m": // millicores
		return cores(math.Floor(value))
	case "seconds":
		return trim2(value)
	case "bytes", "B":
		return binary(math.Floor(value))
	case "megabytes", "Mb", "MB":
		return binary(math.Floor(value * 1024 * 1024))
	case "percent":
		return fmt.Sprintf("%d%%", int(math.Floor(value)))
	default:
		return fmt.Sprintf("%d", int(math.Floor(value)))
	}
}

func cores(millis float64) string {
	if millis >= 1000 {
		return trim2(millis / 1000)
	}
	return trim2(millis) + "m"
}

// trim2 formats v with at most 2 decimals, without trailing zeros.
func trim2(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// binary formats b with a binary unit: 512B, 1.5KiB.
func binary(b float64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	i := 0
	for ; b >= 1024 && i < len(units)-1; i++ {
		b /= 1024
	}
	if i == 0 {
		return fmt.Sprintf("%dB", int(b))
	}
	return trim2(b) + units[i]
}

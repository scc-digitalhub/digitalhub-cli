// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"dhcli/entities/project"
	"dhcli/entities/run"
	"dhcli/handlers/get"
	"dhcli/handlers/metrics"
	"dhcli/storekey"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/resourcemetrics"
)

// metricsInput is the input of get_resource_metrics.
type metricsInput struct {
	Key     string `json:"key,omitempty" jsonschema:"the key of a project or a run (store://...), instead of scope, project and id"`
	Scope   string `json:"scope,omitempty" jsonschema:"whose metrics to read, when key is not given: instance (the whole platform), project, or run"`
	Project string `json:"project,omitempty" jsonschema:"the project; required for the project and run scopes, not allowed for instance"`
	ID      string `json:"id,omitempty" jsonschema:"the id of the run; only for the run scope"`
	Full    bool   `json:"full,omitempty" jsonschema:"also return every data point of each metric as series"`
}

// metricsOutput is the result of get_resource_metrics.
type metricsOutput struct {
	Key     string          `json:"key,omitempty"`
	Metrics []metricSummary `json:"metrics"`
}

// metricSummary is one metric of the result.
type metricSummary struct {
	Name         string                   `json:"name"`
	Unit         string                   `json:"unit,omitempty"`
	UnitInferred bool                     `json:"unit_inferred,omitempty"`
	Quota        *float64                 `json:"quota,omitempty"`
	Summary      map[string]float64       `json:"summary,omitempty"`
	Last         *resourcemetrics.Metric  `json:"last,omitempty"`
	Points       int                      `json:"points"`
	Series       []resourcemetrics.Metric `json:"series,omitempty"`
}

const instanceScope = "instance"

func (t *tools) registerMetrics(s *mcp.Server) {
	addTool(s, &mcp.Tool{
		Name:  "get_resource_metrics",
		Title: "Get resource metrics",
		Description: "Get resource metrics (CPU, memory and similar) of the whole platform, a project or a run. " +
			"Each metric has its unit, a summary (e.g. avg, max), its newest point and how many points it has; " +
			"full adds every point. Units are the platform's (e.g. seconds, bytes, megabytes, percent); " +
			"timestamps are Unix seconds. A project or run with nothing running may have no metrics.",
		InputSchema: enumSchema[metricsInput]("scope", []string{instanceScope, project.Entity, run.Entity}),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.getResourceMetrics)
}

func (t *tools) getResourceMetrics(ctx context.Context, _ *mcp.CallToolRequest, in metricsInput) (*mcp.CallToolResult, metricsOutput, error) {
	in, err := in.resolved()
	if err != nil {
		return nil, metricsOutput{}, err
	}
	ctx, env, done, err := t.begin(ctx, t.callTimeout)
	if err != nil {
		return nil, metricsOutput{}, err
	}
	defer done()
	key := in.Key
	switch {
	case key != "" || in.Scope == instanceScope:
	case in.Scope == project.Entity:
		key = storekey.Prefix + in.Project
	default:
		r, err := callJSON[entity](func(w io.Writer) error {
			return run.Get(ctx, env, w, in.ID, get.Options{Project: in.Project, Output: jsonOutput})
		})
		if err != nil {
			return nil, metricsOutput{}, toolError("get resource metrics", err)
		}
		key = r.Key
	}
	m, err := callJSON[resourcemetrics.ResourceMetrics](func(w io.Writer) error {
		o := metrics.Options{Project: in.Project, Output: jsonOutput}
		switch in.Scope {
		case run.Entity:
			return run.Metrics(ctx, env, w, in.ID, o)
		case project.Entity:
			return project.Metrics(ctx, env, w, in.Project, o)
		default:
			return metrics.Instance(ctx, env, w, o)
		}
	})
	if err != nil {
		return nil, metricsOutput{}, toolError("get resource metrics", err)
	}
	out := summarizeMetrics(m, in.Full)
	out.Key = key
	return nil, out, nil
}

// resolved replaces a key with what it stands for, and requires exactly the arguments the scope
// needs.
func (in metricsInput) resolved() (metricsInput, error) {
	if in.Key != "" {
		if in.Scope != "" || in.Project != "" || in.ID != "" {
			return in, errors.New("give either key, or scope with its arguments, not both")
		}
		k, err := storekey.Parse(in.Key)
		if err != nil {
			return in, err
		}
		in.Key = strings.TrimRight(strings.TrimSpace(in.Key), "/")
		in.Scope, in.Project = k.Entity, k.Project
		if k.Entity == run.Entity {
			in.ID = k.ID
		}
	}
	switch in.Scope {
	case instanceScope:
		if in.Project != "" || in.ID != "" {
			return in, errors.New("project and id are not allowed for the instance scope")
		}
	case project.Entity:
		if in.Project == "" {
			return in, errors.New("project is required for the project scope")
		}
		if in.ID != "" {
			return in, errors.New("id is only for the run scope")
		}
	case run.Entity:
		if in.Project == "" || in.ID == "" {
			return in, errors.New("project and id are required for the run scope")
		}
	default:
		return in, fmt.Errorf("only the platform, a project and a run have resource metrics, not %q: give a key or a scope", in.Scope)
	}
	return in, checkIdentifiers(urlArg{"project", in.Project}, urlArg{"id", in.ID})
}

// summarizeMetrics shapes the metrics: per metric its unit, summary, newest point and point
// count, plus the series when full is set.
func summarizeMetrics(m resourcemetrics.ResourceMetrics, full bool) metricsOutput {
	out := metricsOutput{Metrics: make([]metricSummary, 0, len(m.Metrics))}
	for _, x := range m.Metrics {
		s := metricSummary{Name: x.Name, Unit: x.Unit, Quota: x.Quota, Points: len(x.Metrics)}
		if s.Unit == "" {
			s.Unit = metrics.Unit(x.Name)
			s.UnitInferred = s.Unit != ""
		}
		if len(x.Summary) > 0 {
			s.Summary = make(map[string]float64, len(x.Summary))
			for _, v := range x.Summary {
				s.Summary[v.Name] = v.Value
			}
		}
		if n := len(x.Metrics); n > 0 {
			last := x.Metrics[n-1]
			s.Last = &last
		}
		if full {
			s.Series = x.Metrics
		}
		out.Metrics = append(out.Metrics, s)
	}
	return out
}

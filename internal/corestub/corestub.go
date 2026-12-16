// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package corestub is an in-memory Core for tests: it stores entities under their base paths
// and answers Core's entity, search, patch and lifecycle requests, recording every request.
package corestub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"dhcli/environment"
	"dhcli/internal/s3stub"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

// Request is a recorded request.
type Request struct {
	Method string
	Path   string // without /api/v1
	Query  url.Values
	Body   string
	Auth   string // the Authorization header
}

// Server is the stub.
type Server struct {
	*httptest.Server

	mu       sync.Mutex
	objects  map[string][]map[string]any // base path -> objects, in creation order
	next     int
	handlers map[string]http.HandlerFunc // "METHOD path" -> handler
	Requests []Request
}

// New starts a stub, closed when the test ends.
func New(t *testing.T) *Server {
	s := &Server{objects: map[string][]map[string]any{}, handlers: map[string]http.HandlerFunc{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// Handle answers method on path (without /api/v1) with h, instead of the entity store.
func (s *Server) Handle(method, path string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method+" "+path] = h
}

// Seed stores obj under base (e.g. /-/p1/artifacts) and returns it with its id.
func (s *Server) Seed(base string, obj map[string]any) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store(base, obj)
}

// Objects returns the objects under base.
func (s *Server) Objects(base string) []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]any(nil), s.objects[base]...)
}

// Last returns the last request matching method, or a zero Request.
func (s *Server) Last(method string) Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.Requests) - 1; i >= 0; i-- {
		if s.Requests[i].Method == method {
			return s.Requests[i]
		}
	}
	return Request{}
}

func (s *Server) store(base string, obj map[string]any) map[string]any {
	if id, _ := obj["id"].(string); id == "" {
		s.next++
		obj["id"] = fmt.Sprintf("id%d", s.next)
	}
	if strings.HasPrefix(base, "/-/") {
		obj["project"] = strings.Split(base, "/")[2]
	}
	status, _ := obj["status"].(map[string]any)
	if status == nil {
		status = map[string]any{}
		obj["status"] = status
	}
	if status["state"] == nil {
		status["state"] = "CREATED"
	}
	resource := base[strings.LastIndex(base, "/")+1:]
	// as Core's KeyUtils: the name in lower case, and the id only when it is not the name
	switch last := fmt.Sprint(obj["id"]); {
	case resource == "projects":
		obj["key"] = "store://" + last
	default:
		if name := fmt.Sprint(obj["name"]); obj["name"] != nil && name != last {
			last = strings.ToLower(name) + ":" + last
		}
		obj["key"] = fmt.Sprintf("store://%v/%s/%v/%s", obj["project"], strings.TrimSuffix(resource, "s"), obj["kind"], last)
	}
	s.objects[base] = append(s.objects[base], obj)
	return obj
}

func (s *Server) find(base, id string) (int, map[string]any) {
	for i, o := range s.objects[base] {
		if o["id"] == id {
			return i, o
		}
	}
	return -1, nil
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	path := strings.TrimPrefix(r.URL.Path, "/api/v1")
	s.mu.Lock()
	s.Requests = append(s.Requests, Request{r.Method, path, r.URL.Query(), string(body), r.Header.Get("Authorization")})
	h := s.handlers[r.Method+" "+path]
	s.mu.Unlock()
	if h != nil {
		r.Body = io.NopCloser(bytes.NewReader(body))
		h(w, r)
		return
	}
	if r.URL.Path == "/api/auth" {
		return
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	var base string
	var rest []string
	switch {
	case len(parts) >= 3 && parts[0] == "-":
		base, rest = "/"+strings.Join(parts[:3], "/"), parts[3:]
	case len(parts) >= 1 && parts[0] != "":
		base, rest = "/"+parts[0], parts[1:]
	default:
		http.NotFound(w, r)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case len(rest) == 0 && r.Method == http.MethodPost:
		var obj map[string]any
		if json.Unmarshal(body, &obj) != nil {
			fail(w, 400, "invalid body")
			return
		}
		writeJSON(w, s.store(base, obj))
	case len(rest) == 0 && r.Method == http.MethodGet:
		s.search(w, r, base)
	case len(rest) == 0 && r.Method == http.MethodDelete:
		name := r.URL.Query().Get("name")
		var kept []map[string]any
		for _, o := range s.objects[base] {
			if o["name"] != name {
				kept = append(kept, o)
			}
		}
		s.objects[base] = kept
	case len(rest) == 1:
		s.entity(w, r, base, rest[0], body)
	case len(rest) == 2 && r.Method == http.MethodPost:
		_, o := s.find(base, rest[0])
		if o == nil {
			fail(w, 404, "no such entity")
			return
		}
		o["status"].(map[string]any)["state"] = stateAfter(rest[1])
		if rest[1] == "upload" {
			// as Core on UPLOADING: assign spec.path when missing
			spec, _ := o["spec"].(map[string]any)
			if spec == nil {
				spec = map[string]any{}
				o["spec"] = spec
			}
			if spec["path"] == nil {
				spec["path"] = fmt.Sprintf("s3://datalake/%v/%v/%v/%v/", o["project"], o["kind"], o["name"], o["id"])
			}
		}
		writeJSON(w, o)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) entity(w http.ResponseWriter, r *http.Request, base, id string, body []byte) {
	i, o := s.find(base, id)
	if o == nil {
		fail(w, 404, "no such entity "+id)
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, o)
	case http.MethodDelete:
		s.objects[base] = append(s.objects[base][:i], s.objects[base][i+1:]...)
	case http.MethodPut, http.MethodPatch:
		var in map[string]any
		if json.Unmarshal(body, &in) != nil {
			fail(w, 400, "invalid body")
			return
		}
		if r.Method == http.MethodPut {
			in["id"], in["project"], in["key"] = o["id"], o["project"], o["key"]
			if in["status"] == nil {
				in["status"] = o["status"]
			}
			s.objects[base][i] = in
			writeJSON(w, in)
			return
		}
		for _, k := range []string{"metadata", "status"} {
			if patch, ok := in[k].(map[string]any); ok {
				cur, _ := o[k].(map[string]any)
				if cur == nil {
					cur = map[string]any{}
				}
				for pk, pv := range patch {
					if pv == nil {
						delete(cur, pk)
					} else {
						cur[pk] = pv
					}
				}
				o[k] = cur
			}
		}
		writeJSON(w, o)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) search(w http.ResponseWriter, r *http.Request, base string) {
	q := r.URL.Query()
	var matched []map[string]any
	for _, o := range s.objects[base] {
		ok := true
		for k, v := range q {
			switch k {
			case "page", "size", "sort", "versions":
				continue
			case "state":
				ok = ok && o["status"].(map[string]any)["state"] == v[0]
			case "name", "kind":
				ok = ok && o[k] == v[0]
			case "action": // as Core: within the task
				spec, _ := o["spec"].(map[string]any)
				task, _ := spec["task"].(string)
				ok = ok && strings.Contains(task, v[0])
			case "function", "workflow": // as Core: a key without id matches every version
				spec, _ := o["spec"].(map[string]any)
				ref, _ := spec[k].(string)
				ok = ok && (ref == v[0] || strings.HasPrefix(ref, strings.TrimSuffix(v[0], ":")+":"))
			default:
				spec, _ := o["spec"].(map[string]any)
				ok = ok && spec[k] == v[0]
			}
		}
		if ok {
			matched = append(matched, o)
		}
	}
	if q.Get("versions") != "all" {
		latest := map[any]int{}
		var out []map[string]any
		for _, o := range matched {
			if i, seen := latest[o["name"]]; seen {
				out[i] = o
				continue
			}
			latest[o["name"]] = len(out)
			out = append(out, o)
		}
		matched = out
	}
	if strings.HasPrefix(q.Get("sort"), "created,desc") || strings.HasPrefix(q.Get("sort"), "created,DESC") {
		sort.SliceStable(matched, func(i, j int) bool { return i > j })
	}
	size, _ := strconv.Atoi(q.Get("size"))
	if size <= 0 {
		size = 25
	}
	page, _ := strconv.Atoi(q.Get("page"))
	pages := (len(matched) + size - 1) / size
	from, to := min(page*size, len(matched)), min((page+1)*size, len(matched))
	content := matched[from:to]
	if content == nil {
		content = []map[string]any{}
	}
	writeJSON(w, map[string]any{
		"content": content, "number": page, "size": size, "totalPages": pages,
		"totalElements": len(matched), "last": page >= pages-1,
	})
}

func stateAfter(action string) string {
	switch action {
	case "upload":
		return "UPLOADING"
	case "stop":
		return "STOPPED"
	case "resume", "run":
		return "RUNNING"
	default:
		return strings.ToUpper(action)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	writeJSON(w, map[string]any{"status": status, "message": message})
}

// Env starts a stub and returns it with an environment that reaches it.
func Env(t *testing.T) (*Server, *environment.Env) {
	t.Helper()
	s, _, env := EnvWithStore(t)
	return s, env
}

// EnvWithStore starts a stub and an s3 stub, and returns them with an environment that reaches
// both.
func EnvWithStore(t *testing.T) (*Server, *s3stub.Server, *environment.Env) {
	t.Helper()
	s := New(t)
	store := s3stub.New(t)
	env, err := environment.New(
		core.Config{Endpoint: s.URL, AccessToken: "t"},
		files.Config{Endpoint: store.URL, AccessKey: "k", SecretKey: "s"},
	)
	if err != nil {
		t.Fatal(err)
	}
	return s, store, env
}

// EnvWithBrokenStore returns an environment that reaches s, and a store that fails every request.
func EnvWithBrokenStore(t *testing.T, s *Server) (*environment.Env, *httptest.Server) {
	t.Helper()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "<Error><Code>InternalError</Code></Error>", http.StatusInternalServerError)
	}))
	t.Cleanup(broken.Close)
	env, err := environment.New(
		core.Config{Endpoint: s.URL, AccessToken: "t"},
		files.Config{Endpoint: broken.URL, AccessKey: "k", SecretKey: "s", HTTPClient: &http.Client{}},
	)
	if err != nil {
		t.Fatal(err)
	}
	return env, broken
}

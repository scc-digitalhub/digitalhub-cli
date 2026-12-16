// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package events is what `dhcli events <entity>` does for any entity: subscribe to Core's push
// notifications and print the entities they carry.
package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"dhcli/environment"
	"dhcli/handlers/utils"
	"dhcli/output"

	"github.com/go-stomp/stomp/v3"
	"github.com/gorilla/websocket"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/models"
)

// Options are the flags every events command takes.
type Options struct {
	// Project is the project whose events to stream: Core notifies each project on its own
	// channels, and lets subscribe only to the projects the user can access.
	Project string
	// Name keeps only the events of entities with this name.
	Name   string
	Output string
}

// event is a notification: the entity it is about is in record.
type event struct {
	Record json.RawMessage `json:"record"`
}

// Run subscribes to the notifications of the entities at resource in o.Project, or of the one
// with id, and prints each entity as D until interrupted; progress messages go to errw.
func Run[D models.WithBase](ctx context.Context, env *environment.Env, w, errw io.Writer, resource, id string, o Options) error {
	if o.Project == "" {
		return errors.New("no project given: pass --project or set $" + environment.ProjectVariable)
	}
	f, err := output.ParseFormat(o.Output)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	destination := Destination(o.Project, resource, id)
	subscribed := func() {
		fmt.Fprintf(errw, "Subscribed to %s: waiting for events (Ctrl+C to stop)\n", destination)
	}
	return Stream(ctx, env, destination, subscribed, func(body []byte) {
		var ev event
		if err := json.Unmarshal(body, &ev); err != nil {
			fmt.Fprintf(errw, "warning: could not parse a message: %v\n", err)
			return
		}
		record := []byte(ev.Record)
		if len(record) == 0 {
			record = body
		}
		var d D
		if err := json.Unmarshal(record, &d); err != nil {
			fmt.Fprintf(errw, "warning: could not parse an event: %v\n", err)
			return
		}
		if !matches(d, o) {
			return
		}
		if err := printEvent(w, f, d); err != nil {
			fmt.Fprintf(errw, "warning: could not print an event: %v\n", err)
		}
	})
}

// Stream subscribes to destination, calls subscribed, then onMessage with the body of every
// message, until ctx is done (returning nil) or Core ends the stream.
func Stream(ctx context.Context, env *environment.Env, destination string, subscribed func(), onMessage func(body []byte)) error {
	wsURL, err := websocketURL(env.Endpoint())
	if err != nil {
		return fmt.Errorf("could not derive the WebSocket URL from %q: %w", env.Endpoint(), err)
	}

	wsConn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, http.Header{})
	if err != nil {
		return fmt.Errorf("WebSocket dial failed: %w", err)
	}
	// Closing the WebSocket unblocks the STOMP reader, which closes sub.C and ends the loop.
	defer context.AfterFunc(ctx, func() { wsConn.Close() })()
	opts := []func(*stomp.Conn) error{
		stomp.ConnOpt.AcceptVersion(stomp.V12),
		stomp.ConnOpt.HeartBeat(10*time.Second, 10*time.Second),
	}
	if token := env.AccessToken(); token != "" {
		opts = append(opts, stomp.ConnOpt.Header("Authorization", "Bearer "+token))
	}
	if utils.IsTraceMode() {
		opts = append(opts, stomp.ConnOpt.Logger(stompLogger{utils.GetGlobalLogger()}))
	} else {
		// its errors are returned; by default it also prints them, even when the stream just ends
		opts = append(opts, stomp.ConnOpt.Logger(silentLogger{}))
	}
	conn, err := stomp.Connect(&wsNetConn{conn: wsConn, trace: utils.IsTraceMode()}, opts...)
	if err != nil {
		wsConn.Close()
		return fmt.Errorf("STOMP connect failed: %w", err)
	}
	defer conn.Disconnect()

	sub, err := conn.Subscribe(destination, stomp.AckAuto)
	if err != nil {
		return fmt.Errorf("STOMP subscribe to %q failed: %w", destination, err)
	}
	defer sub.Unsubscribe()
	if subscribed != nil {
		subscribed()
	}

	for msg := range sub.C {
		if msg.Err != nil {
			if ctx.Err() != nil {
				// Interrupted: closing the WebSocket ends the stream.
				return nil
			}
			// Core refused the subscription, or closed the session (e.g. its credentials expired).
			return fmt.Errorf("the events stream of %q was closed: %w", destination, msg.Err)
		}
		onMessage(msg.Body)
	}
	return nil
}

// Destination is Core's channel for the entities at resource in project, or for the one with id:
// /notifications/{project}/{resource}[/{id}].
func Destination(project, resource, id string) string {
	destination := "/notifications/" + project + "/" + resource
	if id != "" {
		destination += "/" + id
	}
	return destination
}

func matches(d models.WithBase, o Options) bool {
	return o.Name == "" || d.GetName() == o.Name
}

func printEvent(w io.Writer, f output.Format, d models.WithBase) error {
	switch f {
	case output.JSON:
		// One event per line.
		data, err := json.Marshal(d)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(data))
		return err
	case output.YAML:
		fmt.Fprintln(w, "---")
		return output.WriteYAML(w, d)
	default:
		if err := output.Describe(w, d); err != nil {
			return err
		}
		_, err := fmt.Fprintln(w, "---")
		return err
	}
}

// websocketURL turns Core's http(s) endpoint into its ws(s)://host/ws URL.
func websocketURL(endpoint string) (string, error) {
	if endpoint == "" {
		return "", errors.New("the endpoint is empty: check the environment")
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(u.Scheme, "https") {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = "/ws"
	u.RawQuery = ""
	return u.String(), nil
}

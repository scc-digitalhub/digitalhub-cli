// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dhcli/environment"

	"github.com/gorilla/websocket"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
)

// stompServer is a Core that accepts the connection and, on a subscription, sends body.
func stompServer(t *testing.T, body string) *environment.Env {
	t.Helper()
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			_, m, err := c.ReadMessage()
			if err != nil {
				return
			}
			frame := string(m)
			switch {
			case strings.HasPrefix(frame, "CONNECT"), strings.HasPrefix(frame, "STOMP"):
				_ = c.WriteMessage(websocket.TextMessage, []byte("CONNECTED\nversion:1.2\nheart-beat:0,0\n\n\x00"))
			case strings.HasPrefix(frame, "SUBSCRIBE"):
				var id string
				for line := range strings.SplitSeq(frame, "\n") {
					if v, ok := strings.CutPrefix(line, "id:"); ok {
						id = strings.TrimSpace(v)
					}
				}
				_ = c.WriteMessage(websocket.TextMessage, []byte("MESSAGE\nsubscription:"+id+"\nmessage-id:1\ndestination:/d\n\n"+body+"\x00"))
			}
		}
	}))
	t.Cleanup(srv.Close)
	env, err := environment.New(core.Config{Endpoint: srv.URL, AccessToken: "t"}, files.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func TestStream(t *testing.T) {
	env := stompServer(t, "hello")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for name, subscribed := range map[string]func(){"with a callback": func() {}, "without": nil} {
		ctx, stop := context.WithCancel(ctx)
		got := ""
		err := Stream(ctx, env, "/notifications/p1/runs/r1", subscribed, func(body []byte) {
			got = string(body)
			stop()
		})
		if err != nil || got != "hello" {
			t.Errorf("%s: message %q, error %v; want hello and no error once interrupted", name, got, err)
		}
		stop()
	}
}

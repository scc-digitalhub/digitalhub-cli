// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package portforward

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

// The data phase of a dh-tcp.v1 tunnel, as in the proxy's docs/tunnel-protocol.md.

const (
	maxMessage   = 32 * 1024 // protocol limit, both directions
	pingInterval = 20 * time.Second
	lostAfter    = 40 * time.Second
	closeWait    = 5 * time.Second // for the answer to a close frame
)

const (
	closeTokenExpired = 4001
	closeTargetFailed = 4002
)

// liveness records the frames received. The peer is lost when nothing arrives for lostAfter
// while this side is reading the tunnel; the time spent delivering to the local connection
// doesn't count.
type liveness struct {
	last   atomic.Int64 // UnixNano of the last frame received
	paused atomic.Bool  // delivering to the local connection, not reading
}

func (l *liveness) seen()   { l.last.Store(time.Now().UnixNano()) }
func (l *liveness) pause()  { l.paused.Store(true) }
func (l *liveness) resume() { l.seen(); l.paused.Store(false) }
func (l *liveness) lost() bool {
	return !l.paused.Load() && time.Since(time.Unix(0, l.last.Load())) > lostAfter
}

// printable makes a response body safe to show on a terminal, on one line.
func printable(b []byte) string {
	return strings.Map(func(r rune) rune {
		if r == utf8.RuneError || !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, string(b))
}

// pump copies bytes both ways between ws and local until the session ends, and returns why: nil
// for a normal end. It closes both.
func pump(ctx context.Context, ws *websocket.Conn, local io.ReadWriteCloser) error {
	parent := ctx
	ctx, cancel := context.WithCancel(ctx) // ends with the session: stops the helpers below
	defer cancel()
	go func() { // unblocks both loops
		<-ctx.Done()
		if parent.Err() != nil { // the forward is stopping: end the session normally
			sendClose(ws, websocket.CloseNormalClosure, "")
		}
		ws.Close()
		local.Close()
	}()

	var alive liveness
	var lost atomic.Bool        // nothing received for lostAfter
	var localClosed atomic.Bool // the local application ended the session
	alive.seen()
	ws.SetReadLimit(maxMessage) // a larger message: the library closes with 1009

	// Any frame shows the proxy is there. A ping is answered by the control goroutine below, not
	// here: this handler runs in the read loop and must not wait. Only the latest ping needs an
	// answer.
	pongs := make(chan string, 1)
	ws.SetPingHandler(func(data string) error {
		alive.seen()
		select {
		case <-pongs:
		default:
		}
		pongs <- data
		return nil
	})
	ws.SetPongHandler(func(string) error { alive.seen(); return nil })

	// Control frames: a ping every pingInterval, and the pongs. They are written without a
	// deadline: while outgoing data waits on flow control, a ping or a pong waits behind it and
	// goes out late.
	go func() {
		t := time.NewTicker(pingInterval)
		defer t.Stop()
		for {
			typ, data := websocket.PingMessage, ""
			select {
			case <-ctx.Done():
				return
			case data = <-pongs:
				typ = websocket.PongMessage
			case <-t.C:
			}
			if ws.WriteControl(typ, []byte(data), time.Time{}) != nil {
				cancel()
				return
			}
		}
	}()

	// Lost connection: nothing received for lostAfter while reading.
	go func() {
		t := time.NewTicker(lostAfter / 4)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if alive.lost() {
					lost.Store(true)
					cancel()
					return
				}
			}
		}
	}()

	// Local → tunnel: each read (at most maxMessage bytes) becomes one binary message.
	go func() {
		buf := make([]byte, maxMessage)
		for {
			n, rerr := local.Read(buf)
			if n > 0 {
				if ws.WriteMessage(websocket.BinaryMessage, buf[:n]) != nil {
					cancel()
					return
				}
			}
			if rerr != nil {
				if ctx.Err() != nil { // the session ended on the other side
					return
				}
				localClosed.Store(true) // the local application closed: normal end
				sendClose(ws, websocket.CloseNormalClosure, "")
				select { // the read loop ends when the proxy answers the close
				case <-ctx.Done():
				case <-time.After(closeWait):
					cancel()
				}
				return
			}
		}
	}()

	// Tunnel → local, with a fixed buffer.
	end := func(err error) error {
		var ce *websocket.CloseError
		switch {
		case localClosed.Load():
			return nil
		case lost.Load():
			return errors.New("connection lost")
		case errors.Is(err, websocket.ErrReadLimit):
			return errors.New("protocol error: message over the size limit")
		case !errors.As(err, &ce): // no close frame: network failure or local cancel
			return err
		}
		switch ce.Code {
		case websocket.CloseNormalClosure:
			return nil
		case websocket.CloseGoingAway:
			return errors.New("proxy restarted, reconnect")
		case closeTokenExpired:
			return errors.New("session ended: token expired")
		case closeTargetFailed:
			return errors.New("the service closed the connection")
		default:
			return fmt.Errorf("tunnel closed: %w", err)
		}
	}
	buf := make([]byte, maxMessage)
	for {
		// The library reassembles a message sent in several frames; an empty message yields no
		// bytes.
		typ, r, err := ws.NextReader()
		if err != nil {
			return end(err)
		}
		alive.seen()
		if typ != websocket.BinaryMessage {
			sendClose(ws, websocket.CloseUnsupportedData, "text message")
			return errors.New("protocol error: text message")
		}
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				alive.pause() // a slow local application is not a lost connection
				_, werr := local.Write(buf[:n])
				alive.resume()
				if werr != nil { // the local application is gone
					if ctx.Err() != nil {
						return end(werr)
					}
					sendClose(ws, websocket.CloseNormalClosure, "")
					return fmt.Errorf("session ended: %w", werr)
				}
			}
			if rerr == io.EOF {
				break // end of this message
			}
			if rerr != nil {
				return end(rerr)
			}
		}
	}
}

// sendClose sends a close frame, waiting at most closeWait for the data in front of it.
func sendClose(ws *websocket.Conn, code int, reason string) {
	_ = ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(closeWait))
}

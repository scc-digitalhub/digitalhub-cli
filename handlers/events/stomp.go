// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package events

import (
	"fmt"
	"net"
	"time"

	"github.com/gorilla/websocket"

	"dhcli/handlers/utils"
)

// wsNetConn wraps a gorilla WebSocket connection so it satisfies net.Conn,
// which is what go-stomp/stomp expects.
type wsNetConn struct {
	conn    *websocket.Conn
	readBuf []byte
	trace   bool // log raw frames; they carry the bearer token and event bodies
}

func (w *wsNetConn) Read(p []byte) (int, error) {
	for len(w.readBuf) == 0 {
		_, msg, err := w.conn.ReadMessage()
		if err != nil {
			return 0, err
		}
		if w.trace {
			utils.GetGlobalLogger().Debug("[STOMP] <<<\n" + string(msg))
		}
		w.readBuf = msg
	}
	n := copy(p, w.readBuf)
	w.readBuf = w.readBuf[n:]
	return n, nil
}

func (w *wsNetConn) Write(p []byte) (int, error) {
	if w.trace {
		utils.GetGlobalLogger().Debug("[STOMP] >>>\n" + string(p))
	}
	err := w.conn.WriteMessage(websocket.BinaryMessage, p)
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *wsNetConn) Close() error                       { return w.conn.Close() }
func (w *wsNetConn) LocalAddr() net.Addr                { return w.conn.LocalAddr() }
func (w *wsNetConn) RemoteAddr() net.Addr               { return w.conn.RemoteAddr() }
func (w *wsNetConn) SetDeadline(t time.Time) error      { return w.conn.SetReadDeadline(t) }
func (w *wsNetConn) SetReadDeadline(t time.Time) error  { return w.conn.SetReadDeadline(t) }
func (w *wsNetConn) SetWriteDeadline(t time.Time) error { return w.conn.SetWriteDeadline(t) }

// stompLogger bridges the stomp.Logger interface to dhcli's global logger so
// that STOMP library-internal messages appear when --trace is set. They can
// include whole frames, so they are not shown with --debug.
type stompLogger struct{ l *utils.StepLogger }

func (s stompLogger) Debugf(f string, v ...interface{}) { s.l.Debug(fmt.Sprintf("[STOMP] "+f, v...)) }
func (s stompLogger) Infof(f string, v ...interface{})  { s.l.Debug(fmt.Sprintf("[STOMP] "+f, v...)) }
func (s stompLogger) Warningf(f string, v ...interface{}) {
	s.l.Debug(fmt.Sprintf("[STOMP] WARN "+f, v...))
}
func (s stompLogger) Errorf(f string, v ...interface{}) {
	s.l.Debug(fmt.Sprintf("[STOMP] ERR "+f, v...))
}
func (s stompLogger) Debug(m string)   { s.l.Debug("[STOMP] " + m) }
func (s stompLogger) Info(m string)    { s.l.Debug("[STOMP] " + m) }
func (s stompLogger) Warning(m string) { s.l.Debug("[STOMP] WARN " + m) }
func (s stompLogger) Error(m string)   { s.l.Debug("[STOMP] ERR " + m) }

// silentLogger drops the messages of the STOMP library.
type silentLogger struct{}

func (silentLogger) Debugf(string, ...interface{})   {}
func (silentLogger) Infof(string, ...interface{})    {}
func (silentLogger) Warningf(string, ...interface{}) {}
func (silentLogger) Errorf(string, ...interface{})   {}
func (silentLogger) Debug(string)                    {}
func (silentLogger) Info(string)                     {}
func (silentLogger) Warning(string)                  {}
func (silentLogger) Error(string)                    {}

// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"net"
	"strconv"
	"testing"
)

func TestListenSamePort(t *testing.T) {
	listeners, err := ListenSamePort(LoopbackAddresses, 0)
	if err != nil {
		t.Fatal(err)
	}
	port := listeners[0].Addr().(*net.TCPAddr).Port
	for _, ln := range listeners {
		if p := ln.Addr().(*net.TCPAddr).Port; p != port {
			t.Errorf("%s: port %d, want %d", ln.Addr(), p, port)
		}
		ln.Close()
	}
	if len(listeners) < 2 {
		t.Skip("no IPv6 loopback here")
	}

	// A given port taken on ::1 by another program is an error, not skipped: a browser picking
	// ::1 for localhost would reach that program.
	other, err := net.Listen("tcp", net.JoinHostPort("::1", strconv.Itoa(port)))
	if err != nil {
		t.Skip("cannot take the port on ::1:", err)
	}
	defer other.Close()
	if ls, err := ListenSamePort(LoopbackAddresses, port); err == nil {
		for _, ln := range ls {
			ln.Close()
		}
		t.Fatal("expected an error with the port taken on ::1")
	}
	if ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port))); err != nil {
		t.Errorf("127.0.0.1 was left listening: %v", err)
	} else {
		ln.Close()
	}
}

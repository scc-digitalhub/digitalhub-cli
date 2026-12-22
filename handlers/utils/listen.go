// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"fmt"
	"net"
	"strconv"
)

// LoopbackAddresses are the addresses localhost resolves to: a browser or a client given
// localhost may pick either.
var LoopbackAddresses = []string{"127.0.0.1", "::1"}

// listenAttempts bounds the picks of a free port that is free on every address.
const listenAttempts = 5

// ListenSamePort listens on every address with the same port (0 picks one). The first address is
// required; the others are optional, as an IPv6 loopback may be missing. An address whose port
// is taken by another program is not optional: a client picking it would reach that program, so
// with port 0 another port is picked, and with a given port it is an error.
func ListenSamePort(addresses []string, port int) ([]net.Listener, error) {
	for attempt := 1; ; attempt++ {
		listeners, err := listenSamePort(addresses, port)
		if err == nil || port != 0 || !isAddrInUse(err) || attempt == listenAttempts {
			return listeners, err
		}
	}
}

func listenSamePort(addresses []string, port int) ([]net.Listener, error) {
	first, err := net.Listen("tcp", net.JoinHostPort(addresses[0], strconv.Itoa(port)))
	if err != nil {
		return nil, fmt.Errorf("failed to listen on %s: %w", net.JoinHostPort(addresses[0], strconv.Itoa(port)), err)
	}
	listeners := []net.Listener{first}
	port = first.Addr().(*net.TCPAddr).Port
	for _, a := range addresses[1:] {
		addr := net.JoinHostPort(a, strconv.Itoa(port))
		ln, err := net.Listen("tcp", addr)
		if isAddrInUse(err) {
			for _, l := range listeners {
				l.Close()
			}
			return nil, fmt.Errorf("failed to listen on %s: %w", addr, err)
		}
		if err != nil {
			GetGlobalLogger().Debug(fmt.Sprintf("not listening on %s: %v", addr, err))
			continue
		}
		listeners = append(listeners, ln)
	}
	return listeners, nil
}

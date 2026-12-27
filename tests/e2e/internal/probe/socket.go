// Package probe checks results through ordinary sockets and files, without
// reading tunnel state from the application.
package probe

import (
	"fmt"
	"net"
	"testing"
	"time"
)

func loopback(network string) (net.Addr, func() error, error) {
	if network == "udp" {
		conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			return nil, nil, err
		}
		return conn.LocalAddr(), conn.Close, nil
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	return l.Addr(), l.Close, nil
}

// Address returns a candidate, not a reservation: intun must bind its own port.
// Scenarios run serially to minimize the handoff window.
func Address(t *testing.T, network string) string {
	t.Helper()
	addr, close, err := loopback(network)
	if err != nil {
		t.Fatal(err)
	}
	if err := close(); err != nil {
		t.Fatal(err)
	}
	return addr.String()
}

// Eventually is for external resources without change notifications, not UI timing.
func Eventually(t *testing.T, check func() error) {
	t.Helper()
	timeout := time.NewTimer(4 * time.Second)
	defer timeout.Stop()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		err := check()
		if err == nil {
			return
		}
		select {
		case <-tick.C:
		case <-timeout.C:
			t.Fatal(err)
		}
	}
}

func Released(t *testing.T, network, addr string) {
	t.Helper()
	Eventually(t, func() error {
		if network == "udp" {
			p, err := net.ListenPacket("udp4", addr)
			if err != nil {
				return fmt.Errorf("UDP socket not released: %w", err)
			}
			return p.Close()
		}
		l, err := net.Listen("tcp4", addr)
		if err != nil {
			return fmt.Errorf("TCP listener not released: %w", err)
		}
		return l.Close()
	})
}

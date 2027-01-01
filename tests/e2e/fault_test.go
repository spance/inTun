package e2e

import (
	"fmt"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
)

func sessions(t *testing.T, s *lab.Endpoint, want int) {
	t.Helper()
	probe.Eventually(t, func() error {
		if n := s.Sessions(); n != want {
			return fmt.Errorf("SSH sockets: got %d, want %d", n, want)
		}
		return nil
	})
}

func TestFault(t *testing.T) {
	t.Run("Blackhole", testBlackhole)
	t.Run("HealthyLink", testHealthyLink)
	for _, op := range []string{"Stop", "Delete", "Disconnect"} {
		t.Run(op+"DuringHandshake", func(t *testing.T) {
			s := openSSH(t)
			s.Hold()
			a := pages.App{Terminal: s.Start(t)}
			listen := probe.Address(t, "tcp")
			check := a.Forbid("Running")
			a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
			a.Expect("Connecting")
			sessions(t, s, 1)
			switch op {
			case "Stop":
				a.Stop()
			case "Delete":
				a.Send("d")
				a.Expect("No tunnels")
			case "Disconnect":
				s.Drop()
			}
			s.Release()
			sessions(t, s, 0)
			if op == "Disconnect" {
				a.Expect("Error", "Reconnect")
			}
			probe.Released(t, "tcp", listen)
			check()
			a.Quit()
		})
	}
	t.Run("DropAndReconnect", func(t *testing.T) {
		s := openSSH(t)
		listen := probe.Address(t, "tcp")
		a := pages.App{Terminal: s.Start(t)}
		a.Map(pages.RemoteTCP, listen, probe.HTTPServer(t))
		a.Expect("Running")
		s.Drop()
		a.Expect("Error", "Reconnect")
		probe.Released(t, "tcp", listen)
		s.Hold()
		a.Send("r")
		a.Expect("Connecting")
		s.Release()
		a.Expect("Running")
		if err := probe.HTTP(listen, []byte("recovered")); err != nil {
			t.Fatal(err)
		}
		a.QuitActive()
		probe.Released(t, "tcp", listen)
	})
	t.Run("RelayDisconnect", func(t *testing.T) {
		s := relayFixture(t, lab.RelayHost{})
		target := probe.UDPServer(t)
		listen := probe.Address(t, "udp")
		a := pages.App{Terminal: s.Start(t)}
		a.Map(pages.RemoteUDP, listen, target.Addr)
		a.Expect("Running")
		s.Drop()
		a.Expect("Error", "Reconnect")
		probe.Released(t, "udp", listen)
		a.Send("r")
		a.Expect("Running")
		target.Exchange(t, listen)
		a.QuitActive()
		probe.Released(t, "udp", listen)
	})
	t.Run("AbortExit", func(t *testing.T) {
		s := openSSH(t)
		listen := probe.Address(t, "tcp")
		a := pages.App{Terminal: s.Start(t)}
		a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
		a.Expect("Running")
		a.Send("q")
		a.Expect("Confirm Exit")
		a.Resize(28, 6)
		a.Expect("Exit? y/n")
		a.Send("\rn")
		a.Expect("Resize to 32x8")
		a.Resize(132, 32)
		a.Expect("Running")
		if err := probe.HTTP(listen, []byte("still active")); err != nil {
			t.Fatal(err)
		}
		a.Send("d")
		a.Expect("No tunnels")
		probe.Released(t, "tcp", listen)
		a.Quit()
	})
	t.Run("BusyTCP", func(t *testing.T) {
		s := openSSH(t)
		occupied := probe.HTTPServer(t)
		a := pages.App{Terminal: s.Start(t)}
		check := a.Forbid("Running")
		a.Map(pages.LocalTCP, occupied, probe.HTTPServer(t))
		a.Expect("Error", "Reconnect", "LISTEN_FAILED", occupied)
		check()
		if err := probe.HTTP(occupied, []byte("original service")); err != nil {
			t.Fatal(err)
		}
		a.Quit()
	})
	t.Run("BusyUDP", func(t *testing.T) {
		s := relayFixture(t, lab.RelayHost{})
		occupied := probe.UDPServer(t)
		a := pages.App{Terminal: s.Start(t)}
		check := a.Forbid("Running")
		a.Map(pages.RemoteUDP, occupied.Addr, probe.UDPServer(t).Addr)
		// The OS translates the bind message. Check the failure code, address
		// and that the original listener still owns the socket.
		a.Expect("Error", "Reconnect", "UDP_LISTEN_FAILED", occupied.Addr)
		check()
		occupied.Exchange(t, occupied.Addr)
		a.Quit()
	})
}

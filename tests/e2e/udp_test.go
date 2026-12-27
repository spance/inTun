package e2e

import (
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func relayFixture(t *testing.T, opts lab.RelayHost) *lab.Endpoint {
	t.Helper()
	s := lab.Prepare(t, lab.New(t, binary), nil)
	s.Relay(t, opts)
	return s
}

func TestUDP(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode pages.Mode
	}{
		{"Local", pages.LocalUDP}, {"Remote", pages.RemoteUDP},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := make(chan struct{})
			requests := make(chan string, 1)
			s := relayFixture(t, lab.RelayHost{BeforeReady: start, Requested: requests})
			target := probe.UDPServer(t)
			listen := probe.Address(t, "udp")
			want := "target " + target.Addr
			if tc.mode == pages.RemoteUDP {
				want = "listen " + listen
			}
			a := pages.App{Terminal: s.Start(t)}
			check := a.Forbid("Running")
			a.Map(tc.mode, listen, target.Addr)
			select {
			case got := <-requests:
				if got != want {
					t.Fatalf("relay requested %s, want %s", got, want)
				}
			case <-time.After(terminal.Timeout):
				t.Fatal("missing relay request")
			}
			a.Expect("Connecting", "UDP")
			check()
			close(start)
			a.Expect("Running", "UDP")
			target.Exchange(t, listen)
			a.Stop()
			probe.Released(t, "udp", listen)
			a.Quit()
		})
	}
}

func TestUDPStartupFailure(t *testing.T) {
	for _, fault := range []string{"missing", "malformed"} {
		for _, mode := range []pages.Mode{pages.LocalUDP, pages.RemoteUDP} {
			t.Run(fault+"/"+map[pages.Mode]string{pages.LocalUDP: "Local", pages.RemoteUDP: "Remote"}[mode], func(t *testing.T) {
				s := relayFixture(t, lab.RelayHost{Failure: fault})
				target := probe.UDPServer(t)
				listen := probe.Address(t, "udp")
				a := pages.App{Terminal: s.Start(t)}
				check := a.Forbid("Running")
				a.Map(mode, listen, target.Addr)
				a.Expect("Error", "Remote UDP relay unavailable", "compatible intun")
				check()
				probe.Released(t, "udp", listen)
				a.Quit()
			})
		}
	}
}

func TestRemoteUDPExposure(t *testing.T) {
	s := relayFixture(t, lab.RelayHost{})
	a := pages.App{Terminal: s.Start(t)}
	a.Map(pages.RemoteUDP, "0.0.0.0:41000", "127.0.0.1:5353")
	a.Expect("Expose Remote UDP", "0.0.0.0:41000", "127.0.0.1:5353")
	a.Send("n")
	a.Expect("Remote Listen", "Tunnel Ports")
	a.Send(terminal.Clear + "127.0.0.1:0" + terminal.Enter)
	a.Expect("invalid remote listen")
	a.Send("\x03")
	a.Exit()
}

package e2e

import (
	"net"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func TestHistory(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode pages.Mode
	}{
		{"LocalTCP", pages.LocalTCP}, {"RemoteTCP", pages.RemoteTCP},
		{"LocalUDP", pages.LocalUDP}, {"RemoteUDP", pages.RemoteUDP}, {"Dynamic", pages.Dynamic},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s *lab.Endpoint
			var udp *probe.Echo
			var network, target string
			if tc.mode == pages.LocalUDP || tc.mode == pages.RemoteUDP {
				s = relayFixture(t, lab.RelayHost{})
				udp = probe.UDPServer(t)
				network, target = "udp", udp.Addr
			} else {
				s = openSSH(t)
				network, target = "tcp", probe.HTTPServer(t)
			}
			listen := probe.Address(t, network)
			a := pages.App{Terminal: s.Start(t)}
			a.Map(tc.mode, listen, target)
			a.Expect("Running")
			a.QuitActive()
			probe.Released(t, network, listen)

			first, second := listen, target
			switch tc.mode {
			case pages.RemoteTCP, pages.RemoteUDP:
				first, second = target, listen
			case pages.Dynamic:
				_, first, _ = net.SplitHostPort(listen)
				second = ""
			}
			// Deliberately do not select a mode or type any address on restart.
			b := pages.App{Terminal: s.Start(t)}
			b.Send("c")
			b.Expect("Select Host", "lab")
			b.Send(terminal.Enter)
			b.Expect("Select Tunnel Type", "Recent")
			b.Send(terminal.Enter)
			b.Expect("Tunnel Ports", first+"_")
			b.Send(terminal.Enter)
			if second != "" {
				b.Expect("Tunnel Ports", second+"_")
				b.Send(terminal.Enter)
			}
			b.Expect("Running")
			switch {
			case udp != nil:
				udp.Exchange(t, listen)
			case tc.mode == pages.Dynamic:
				if err := probe.HTTPVia(listen, target, []byte("restored proxy")); err != nil {
					t.Fatal(err)
				}
			default:
				if err := probe.HTTP(listen, []byte("restored route")); err != nil {
					t.Fatal(err)
				}
			}
			b.QuitActive()
			probe.Released(t, network, listen)
		})
	}
}

func TestFailedMappingKeepsHistory(t *testing.T) {
	s := openSSH(t)
	a := pages.App{Terminal: s.Start(t)}
	target := probe.HTTPServer(t)
	listen := probe.Address(t, "tcp")
	a.Map(pages.LocalTCP, listen, target)
	a.Expect("Running")
	a.Stop()
	occupied := probe.HTTPServer(t)
	a.Map(pages.LocalTCP, occupied, probe.HTTPServer(t))
	a.Expect("LISTEN_FAILED", occupied)
	a.Quit()

	b := pages.App{Terminal: s.Start(t)}
	b.Choose(pages.LocalTCP)
	b.Expect(listen + "_")
	b.Send(terminal.Enter)
	b.Expect("Remote Target", target+"_")
	b.Send(terminal.Enter)
	b.Expect("Running")
	if err := probe.HTTP(listen, []byte("last good mapping")); err != nil {
		t.Fatal(err)
	}
	b.QuitActive()
}

package e2e

import (
	"net"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

type lossCase struct {
	name       string
	mode       pages.Mode
	drop       func(*lab.Link)
	idle, jump bool
}

func testBlackhole(t *testing.T) {
	for _, tc := range []lossCase{
		{name: "TCP", mode: pages.LocalTCP},
		{name: "UDP", mode: pages.LocalUDP},
		{name: "SOCKSUpstream", mode: pages.Dynamic, drop: (*lab.Link).LoseUpstream},
		{name: "UDPDownstream", mode: pages.LocalUDP, drop: (*lab.Link).LoseDownstream},
		{name: "ProxyJump", mode: pages.LocalTCP, jump: true},
		{name: "Idle", mode: pages.LocalTCP, idle: true},
		{name: "RemoteTCP", mode: pages.RemoteTCP},
		{name: "RemoteUDP", mode: pages.RemoteUDP},
	} {
		t.Run(tc.name, tc.check)
	}
}

func (tc lossCase) check(t *testing.T) {
	var s *lab.Endpoint
	var target, listen, network string
	var exchange func()
	if tc.mode == pages.LocalUDP || tc.mode == pages.RemoteUDP {
		s = relayFixture(t, lab.RelayHost{})
		echo := probe.UDPServer(t)
		network, target = "udp", echo.Addr
		exchange = func() { echo.Exchange(t, listen) }
	} else {
		s = openSSH(t)
		network, target = "tcp", probe.HTTPServer(t)
		exchange = func() {
			addr, proxy := listen, ""
			if tc.mode == pages.Dynamic {
				addr, proxy = target, listen
			}
			if err := probe.HTTPVia(proxy, addr, []byte("echo")); err != nil {
				t.Fatal(err)
			}
		}
	}

	var link *lab.Link
	if tc.jump {
		_, link = viaJump(t, s, true)
	} else {
		link = s.Intercept(t, false)
	}
	listen = probe.Address(t, network)
	a := pages.App{Terminal: s.Start(t)}
	a.Map(tc.mode, listen, target)
	a.Expect("Running", "RTT")
	exchange()

	quiet := tc.idle || tc.mode == pages.RemoteTCP || tc.mode == pages.RemoteUDP
	if quiet {
		// Let channel teardown and its one-second early-probe window pass.
		time.Sleep(2 * time.Second)
	}
	if tc.drop == nil {
		tc.drop = (*lab.Link).Blackhole
	}
	tc.drop(link)
	start := time.Now()
	// Remote traffic alone cannot wake the client across a dead SSH path.
	budget := terminal.Timeout
	if quiet {
		budget = 40 * time.Second
	}
	if tc.mode == pages.Dynamic {
		if err := probe.HTTPVia(listen, target, []byte("after outage")); err == nil {
			t.Fatal("request crossed a stalled SOCKS tunnel")
		}
	} else if !tc.idle {
		c, err := net.DialTimeout(network, listen, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := c.Write([]byte("after outage")); err != nil {
			t.Fatal(err)
		}
	}
	a.ExpectWithin(budget-time.Since(start), "Error", "keepalive timed out", "Reconnect")
	elapsed := time.Since(start)
	if elapsed > budget || (tc.idle && elapsed < 25*time.Second) {
		t.Fatalf("visible timeout after %s, budget %s", elapsed, budget)
	}
	t.Logf("outage to visible timeout: %s", elapsed.Round(time.Millisecond))
	sessions(t, s, 0)
	sessions(t, link.Endpoint, 0)
	probe.Released(t, network, listen)
	a.Send("r")
	a.Expect("Running")
	exchange()
	a.QuitActive()
}

package e2e

import (
	"net"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
)

func testBlackhole(t *testing.T) {
	t.Run("TCP", func(t *testing.T) {
		s := openSSH(t)
		listen := probe.Address(t, "tcp")
		target := probe.HTTPServer(t)
		checkSilentLoss(t, s, pages.LocalTCP, "tcp", listen, target, func() {
			if err := probe.HTTP(listen, []byte("echo")); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("UDP", func(t *testing.T) {
		s := relayFixture(t, lab.RelayHost{})
		listen := probe.Address(t, "udp")
		target := probe.UDPServer(t)
		checkSilentLoss(t, s, pages.LocalUDP, "udp", listen, target.Addr, func() {
			target.Exchange(t, listen)
		})
	})
}

func checkSilentLoss(t *testing.T, s *lab.Endpoint, mode pages.Mode, network, listen, target string, exchange func()) {
	t.Helper()
	link := s.Intercept(t, false)
	a := pages.App{Terminal: s.Start(t)}
	a.Map(mode, listen, target)
	a.Expect("Running")
	exchange()

	link.Blackhole()
	start := time.Now()
	client, err := net.DialTimeout(network, listen, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.Write([]byte("after outage")); err != nil {
		t.Fatal(err)
	}
	a.Expect("Error", "keepalive timed out", "Reconnect")
	t.Logf("traffic to visible timeout: %s", time.Since(start).Round(time.Millisecond))
	probe.Released(t, network, listen)
	sessions(t, s, 0)

	a.Send("r")
	a.Expect("Running")
	exchange()
	a.QuitActive()
}

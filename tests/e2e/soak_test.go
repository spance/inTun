package e2e

import (
	"bytes"
	"os"
	"strconv"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
)

// Reuse the process and both endpoints. Starting a new process per round
// would hide leaked sessions and failures to retire a previous generation.
func TestSoak(t *testing.T) {
	n := 30
	if v, ok := os.LookupEnv("INTUN_SOAK_CYCLES"); ok {
		count, err := strconv.Atoi(v)
		if err != nil || count < 1 {
			t.Fatal("INTUN_SOAK_CYCLES must be positive")
		}
		n = count
	}
	t.Run("LocalTCP", func(t *testing.T) {
		s := openSSH(t)
		listen := probe.Address(t, "tcp")
		a := pages.App{Terminal: s.Start(t)}
		a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
		rounds(t, n, s, a, "tcp", listen, func(i int) {
			if err := probe.HTTP(listen, bytes.Repeat([]byte{byte(i)}, 64<<10)); err != nil {
				t.Fatalf("HTTP cycle %d: %v", i, err)
			}
		})
	})
	t.Run("RemoteUDP", func(t *testing.T) {
		s := relayFixture(t, lab.RelayHost{})
		target := probe.UDPServer(t)
		listen := probe.Address(t, "udp")
		a := pages.App{Terminal: s.Start(t)}
		a.Map(pages.RemoteUDP, listen, target.Addr)
		rounds(t, n, s, a, "udp", listen, func(int) { target.Exchange(t, listen) })
	})
}

func rounds(t *testing.T, n int, s *lab.Endpoint, a pages.App, network, listen string, exchange func(int)) {
	t.Helper()
	for i := range n {
		if i > 0 {
			a.Send("s")
		}
		a.Expect("Running")
		exchange(i + 1)
		a.Stop()
		probe.Released(t, network, listen)
		sessions(t, s, 0)
	}
	a.Quit()
	t.Logf("%d cycles completed", n)
}

package e2e

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

// One process, two different SSH endpoints, repeated transfer interruptions.
// Each round ends at the same quiescent screen with no active SSH sessions.
func TestEndurance(t *testing.T) {
	value := os.Getenv("INTUN_E2E_DURATION")
	if value == "" {
		t.Skip("opt in with INTUN_E2E_DURATION")
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		t.Fatal("INTUN_E2E_DURATION must be a positive duration")
	}
	s := openSSH(t)
	link := s.Intercept(t, true)
	defer link.Resume()
	relay := relayFixture(t, lab.RelayHost{})
	lab.Write(t, filepath.Join(s.SSH, "relay-key"), read(t, filepath.Join(relay.SSH, "identity")))
	lab.Write(t, filepath.Join(s.SSH, "known_hosts"), append(read(t, filepath.Join(s.SSH, "known_hosts")), read(t, filepath.Join(relay.SSH, "known_hosts"))...))
	s.Config(t, link.Profile("lab")+strings.Replace(relay.Profile("relay"), "~/.ssh/identity", "~/.ssh/relay-key", 1))
	s.ResourceLog = filepath.Join(s.Home, "resources.log")
	lab.Write(t, filepath.Join(s.Remote, marker), nil)
	lab.Write(t, filepath.Join(s.Remote, "copy.txt"), bytes.Repeat([]byte("data"), 65536))
	dst := filepath.Join(s.Local, "copy.txt")
	original := []byte("preserve")
	lab.Write(t, dst, original)
	tcp, udp := probe.Address(t, "tcp"), probe.Address(t, "udp")
	http, echo := probe.HTTPServer(t), probe.UDPServer(t)
	a := pages.App{Terminal: s.Start(t)}
	exchange := func() {
		t.Helper()
		if err := probe.HTTP(tcp, []byte("alive")); err != nil {
			t.Fatal(err)
		}
		echo.Exchange(t, udp)
	}
	start := time.Now()
	interval := min(60*time.Second, duration/5)
	var samples []probe.Resources
	for round := 1; ; round++ {
		next := time.Now().Add(interval)
		a.Map(pages.LocalTCP, tcp, http)
		a.Expect("RUN 1", tcp)
		a.MapHost(1, pages.RemoteUDP, udp, echo.Addr)
		a.Expect("RUN 2", "UDP REMOTE", udp)
		exchange()
		a.Send(terminal.Up)
		interruptDownload(t, a, s, link)
		assertFile(t, dst, original)
		noTemps(t, s.Local)
		echo.Exchange(t, udp)
		a.Send("r")
		a.Expect("RUN 2")
		for {
			exchange()
			if time.Until(next) < time.Second {
				break
			}
			time.Sleep(time.Second)
		}
		a.Send("s")
		a.Expect("STOP 1", "RUN 1")
		probe.Released(t, "tcp", tcp)
		a.Send("d")
		a.Expect("ALL 1", "RUN 1")
		a.Stop()
		a.Send("d")
		a.Expect("No tunnels")
		probe.Released(t, "udp", udp)
		for _, server := range []*lab.Endpoint{s, link.Endpoint, relay} {
			sessions(t, server, 0)
		}
		r := probe.Snapshot(t, a.PID(), s.ResourceLog)
		samples = append(samples, r)
		t.Logf("cycle=%d elapsed=%s rss_kib=%d goroutines=%d handles=%d cpu=%s", round, time.Since(start).Round(time.Second), r.RSSKiB, r.Goroutines, r.Handles, r.CPU)
		if round >= 4 && time.Since(start) >= duration {
			break
		}
	}
	a.Quit()
	if err := probe.CheckRetention(samples); err != nil {
		t.Fatal(err)
	}
}

func interruptDownload(t *testing.T, a pages.App, s *lab.Endpoint, link *lab.Link) {
	t.Helper()
	a.OpenFiles(marker)
	a.SelectFirst(true, "copy.txt")
	a.Send("s")
	a.Expect("Confirm Overwrite")
	link.Arm()
	a.Send(terminal.Enter)
	link.Wait(t)
	s.Drop()
	link.Resume()
	a.Expect("SFTP download failed", "OK")
	a.Dismiss(terminal.Enter)
	a.Send("q")
	a.Expect("TUNNELS", "Error", "RUN 1")
}

package e2e

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func openSSH(t *testing.T) *lab.Endpoint {
	t.Helper()
	s := lab.Prepare(t, lab.New(t, binary), nil)
	s.ServeSSH(t)
	return s
}

func TestTCP(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  pages.Mode
		route string
	}{
		{"Local", pages.LocalTCP, "LOCAL"},
		{"Remote", pages.RemoteTCP, "REMOTE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := lab.Prepare(t, lab.New(t, binary), nil)
			s.ServeForwarding(t, strings.ToLower(tc.route))
			s.Hold()
			target := probe.HTTPServer(t)
			listen := probe.Address(t, "tcp")
			a := pages.App{Terminal: s.Start(t)}
			check := a.Forbid("Running")
			a.Map(tc.mode, listen, target)
			a.Expect("Connecting", tc.route+" "+listen, target)
			probe.Released(t, "tcp", listen)
			check()
			s.Release()
			a.Expect("Running", "Stop")
			if err := probe.HTTP(listen, bytes.Repeat([]byte("echo"), 1024)); err != nil {
				t.Fatal(err)
			}
			traffic := regexp.MustCompile("TX +[1-9][0-9.]* KB +RX +[1-9][0-9.]* KB")
			a.Until("both traffic counters increased", traffic.MatchString)
			a.Stop()
			probe.Released(t, "tcp", listen)
			a.Quit()
		})
	}
}

func TestConcurrentClients(t *testing.T) {
	for _, mode := range []pages.Mode{pages.LocalTCP, pages.RemoteTCP} {
		t.Run(map[pages.Mode]string{pages.LocalTCP: "Local", pages.RemoteTCP: "Remote"}[mode], func(t *testing.T) {
			s := openSSH(t)
			listen := probe.Address(t, "tcp")
			a := pages.App{Terminal: s.Start(t)}
			a.Map(mode, listen, probe.HTTPServer(t))
			a.Expect("Running")
			var wg sync.WaitGroup
			for i := range 6 {
				wg.Go(func() {
					if err := probe.HTTP(listen, bytes.Repeat([]byte{byte(i)}, 65536+i)); err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
			a.QuitActive()
			probe.Released(t, "tcp", listen)
		})
	}
}

func TestTunnelSelection(t *testing.T) {
	s := openSSH(t)
	a := pages.App{Terminal: s.Start(t)}
	first := probe.Address(t, "tcp")
	a.Map(pages.LocalTCP, first, probe.HTTPServer(t))
	a.Expect("RUN 1", "Running")
	second := probe.Address(t, "tcp")
	a.Map(pages.RemoteTCP, second, probe.HTTPServer(t))
	a.Expect("ALL 2", "RUN 2", first, second)
	a.Send("\t")
	a.Expect("State", "Route", "Details")
	a.Send(terminal.Up + "\t")
	a.Expect("Compact", first, second)
	a.Stop()
	a.Expect("RUN 1", "STOP 1")
	probe.Released(t, "tcp", first)
	if err := probe.HTTP(second, []byte("unselected route")); err != nil {
		t.Fatal(err)
	}
	a.Send("d")
	a.Expect("ALL 1", "RUN 1", second)
	a.QuitActive()
	probe.Released(t, "tcp", second)
}

func viaJump(t *testing.T, end *lab.Endpoint, intercept bool) (*lab.Endpoint, *lab.Link) {
	t.Helper()
	jump := lab.Prepare(t, lab.New(t, binary), nil)
	// Use the same disposable client identity at each hop, distinct host keys.
	lab.Write(t, filepath.Join(jump.SSH, "authorized"), read(t, filepath.Join(end.SSH, "authorized")))
	jump.ServeSSH(t)
	peer := jump
	var link *lab.Link
	if intercept {
		link = jump.Intercept(t, false)
		peer = link.Endpoint
	}
	end.Config(t, end.Profile("lab")+" ProxyJump bastion\n"+peer.Profile("bastion"))
	lab.Write(t, filepath.Join(end.SSH, "known_hosts"), append(read(t, filepath.Join(end.SSH, "known_hosts")), read(t, filepath.Join(jump.SSH, "known_hosts"))...))
	return jump, link
}

func TestProxyJump(t *testing.T) {
	end := openSSH(t)
	jump, _ := viaJump(t, end, false)
	jump.Hold()
	a := pages.App{Terminal: end.Start(t)}
	listen := probe.Address(t, "tcp")
	a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
	a.Expect("Connecting")
	jump.Release()
	a.Expect("Running")
	if err := probe.HTTP(listen, []byte("via jump")); err != nil {
		t.Fatal(err)
	}
	jump.Drop()
	a.Expect("Error", "Reconnect")
	probe.Released(t, "tcp", listen)
	a.Quit()
}

package e2e

import (
	"net"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
)

// A stalled application is not a lost SSH session. Verify recovery on the
// original listener without sending a reconnect key.
func testHealthyLink(t *testing.T) {
	t.Run("BriefPause", func(t *testing.T) {
		s := openSSH(t)
		link := s.Intercept(t, true)
		defer link.Resume()
		a := pages.App{Terminal: s.Start(t)}
		listen := probe.Address(t, "tcp")
		a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
		a.Expect("Running", "RTT")
		check := a.Forbid("Error")
		link.PauseNext()
		done := make(chan error, 1)
		go func() { done <- probe.HTTP(listen, []byte("delayed")) }()
		link.Wait(t)
		time.Sleep(1500 * time.Millisecond) // Exceed the grace interval, not the reply timeout.
		link.Resume()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		check()
		a.QuitActive()
	})
	t.Run("RefusedTCP", func(t *testing.T) {
		s := openSSH(t)
		a := pages.App{Terminal: s.Start(t)}
		target := probe.Address(t, "tcp")
		listen := probe.Address(t, "tcp")
		a.Map(pages.LocalTCP, listen, target)
		a.Expect("Running")
		check := a.Forbid("Error")
		if err := probe.HTTP(listen, nil); err == nil {
			t.Fatal("closed target served HTTP")
		}
		probe.StartHTTPAt(t, target)
		if err := probe.HTTP(listen, []byte("back")); err != nil {
			t.Fatal(err)
		}
		check()
		a.QuitActive()
	})
	t.Run("QuietUDP", func(t *testing.T) {
		s := relayFixture(t, lab.RelayHost{})
		target, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer target.Close()
		listen := probe.Address(t, "udp")
		a := pages.App{Terminal: s.Start(t)}
		a.Map(pages.LocalUDP, listen, target.LocalAddr().String())
		a.Expect("Running", "RTT")
		check := a.Forbid("Error")
		c, err := net.Dial("udp4", listen)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := c.Write([]byte("ping")); err != nil {
			t.Fatal(err)
		}
		_ = target.SetReadDeadline(time.Now().Add(3 * time.Second))
		buf := make([]byte, 16)
		n, peer, err := target.ReadFrom(buf)
		if err != nil || string(buf[:n]) != "ping" {
			t.Fatalf("target did not receive payload: %v", err)
		}
		time.Sleep(7 * time.Second) // Long enough for a failed fast probe to surface.
		if _, err := target.WriteTo([]byte("pong"), peer); err != nil {
			t.Fatal(err)
		}
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		if n, err := c.Read(buf); err != nil || string(buf[:n]) != "pong" {
			t.Fatalf("delayed response failed: %v", err)
		}
		check()
		a.QuitActive()
	})
}

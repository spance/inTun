package tui

import (
	"strconv"
	"testing"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/tunnels"
	"github.com/spance/intun/internal/tunnel"
)

func BenchmarkTunnelView(b *testing.B) {
	for _, n := range []int{1, 10, 100} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			m := newTestModel(nil)
			defer m.Close()
			m.width, m.height = 120, 32
			cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "test"}
			for i := range n {
				if _, err := m.manager.Create(tunnel.CreateRequest{Name: "example", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "127.0.0.1:0", RemoteAddr: "127.0.0.1:22"}}); err != nil {
					b.Fatal(err)
				}
				m.list.Select(i)
			}
			m.list.Sample()
			b.ReportAllocs()
			for b.Loop() {
				_ = m.View().Content
			}
		})
	}
}

// Hold acquisition constant to detect accidental rendering of off-screen rows.
func BenchmarkLargeListRender(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			items := make([]tunnel.Snapshot, n)
			for i := range items {
				items[i] = tunnel.Snapshot{ID: i + 1, Name: "example", Status: tunnel.StatusRunning, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "127.0.0.1:8080", RemoteAddr: "127.0.0.1:80"}}
			}
			list := tunnels.New(&listControlsStub{items: items})
			list.Select(n / 2)
			frame := list.Frame()
			b.ReportAllocs()
			for b.Loop() {
				_ = list.View(frame, 120, 30)
			}
		})
	}
}

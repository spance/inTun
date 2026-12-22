package tui

import (
	"strconv"
	"testing"

	"github.com/spance/intun/internal/platform"
)

func BenchmarkTunnelView(b *testing.B) {
	for _, n := range []int{1, 10, 100} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			m := newTestModel(nil)
			defer m.Close()
			m.width, m.height = 120, 32
			cfg := &platform.SSHConfig{Host: "example.com", Port: "22", User: "test"}
			for i := range n {
				if _, err := m.manager.Create("example", cfg, platform.Local, "127.0.0.1:0", "127.0.0.1:22"); err != nil {
					b.Fatal(err)
				}
				m.selectedIndex = i
			}
			m.sampleTunnelTraffic()
			b.ReportAllocs()
			for b.Loop() {
				_ = m.View().Content
			}
		})
	}
}

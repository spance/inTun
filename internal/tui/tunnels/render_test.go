package tunnels

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func TestDetailQualityColumn(t *testing.T) {
	var list List
	host := strings.Repeat("edge.", 32) + "example.com"
	item := tunnel.Snapshot{
		ID: 1, Name: host,
		Forward: session.ForwardSpec{Type: session.Local, LocalAddr: host + ":12345", RemoteAddr: host + ":54321"},
	}
	for _, tc := range []struct {
		status tunnel.Status
		known  bool
		ms     int
		badge  string
		rtt    string
	}{
		{tunnel.StatusRunning, true, 8, "  Running   ", "  RTT 8ms   "},
		{tunnel.StatusRunning, true, 1245, "  Running   ", " RTT 1245ms "},
		{tunnel.StatusRunning, true, 100000, "  Running   ", " RTT >=100s "},
		{tunnel.StatusRunning, false, 0, "  Running   ", "            "},
		{tunnel.StatusConnecting, false, 0, " Connecting ", "            "},
		{tunnel.StatusStopped, true, 45, "  Stopped   ", "            "},
		{tunnel.StatusError, false, 0, "   Error    ", "            "},
	} {
		item.Status, item.LatencyKnown, item.Latency = tc.status, tc.known, time.Duration(tc.ms)*time.Millisecond
		for _, focused := range []bool{false, true} {
			for _, width := range []int{102, 103, 120, 164} {
				row := ansi.Strip(list.renderRow(item, width, 12, focused))
				lines := strings.Split(row, "\n")
				if len(lines) != 5 || lipgloss.Width(row) != width {
					t.Fatalf("unexpected size at %d:\n%s", width, row)
				}
				// From the right edge: frame, traffic pair, gap, quality column.
				start := width - 2 - 30 - 2 - 12
				for i, want := range []string{tc.badge, tc.rtt} {
					if got := ansi.Cut(lines[i+1], start-2, start+14); got != "  "+want+"  " {
						t.Fatalf("quality column or gap = %q, want %q between gaps:\n%s", got, want, row)
					}
				}
				for _, port := range []string{":12345", ":54321"} {
					if !strings.Contains(ansi.Cut(lines[2], 2, start-2), port) {
						t.Fatalf("lost %s in route:\n%s", port, row)
					}
				}
			}
		}
	}
}

func TestStackedTunnelAtMinimumHeight(t *testing.T) {
	var list List
	const height = 6 // An eight-row terminal minus the title and command bar.
	host := strings.Repeat("gateway.", 16) + "example.com"
	item := tunnel.Snapshot{
		ID: 27, Name: host, Status: tunnel.StatusRunning, LatencyKnown: true, Latency: 1250 * time.Millisecond,
		Forward: session.ForwardSpec{
			Type: session.Remote, Protocol: session.UDP,
			RemoteAddr: host + ":54321", LocalAddr: "[2001:db8:123:456::1]:65432",
		},
	}
	for width := 32; width < 88; width++ {
		row := ansi.Strip(list.renderRow(item, width, height, true))
		lines := strings.Split(row, "\n")
		if len(lines) != height || lipgloss.Width(row) != width || !strings.Contains(lines[1], "Running") {
			t.Fatalf("bad heading or size at %d:\n%s", width, row)
		}
		target := 2
		if width < 56 {
			target++ // The route no longer fits on one line.
		}
		if !strings.Contains(lines[2], ":54321") || !strings.Contains(lines[target], ":65432") ||
			!strings.Contains(lines[target+1], "TX") || !strings.Contains(lines[target+1], "RX") {
			t.Fatalf("missing port or misplaced totals at %d:\n%s", width, row)
		}
	}
}

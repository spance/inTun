package tunnels

import (
	"math"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/tunnel"
)

func TestMetricNumberAndUnitColumns(t *testing.T) {
	item := tunnel.Snapshot{
		UploadSpeed: 512, DownloadSpeed: 12 << 20,
		UploadBytes: 7 << 20, DownloadBytes: 23 << 10,
	}
	for _, width := range []int{28, 29, 30, 80, 116} {
		m := metricsFor(item, width)
		speed, total := ansi.Strip(m.rates), ansi.Strip(m.totals)
		for _, pair := range [][2]string{
			{"↑", "TX"}, {"↓", "RX"},
			{".50 KB/s", ".00 MB"}, {".00 MB/s", ".00 KB"},
			{"KB/s", "MB"}, {"MB/s", "KB"},
		} {
			a, _, okA := strings.Cut(speed, pair[0])
			b, _, okB := strings.Cut(total, pair[1])
			if !okA || !okB || lipgloss.Width(a) != lipgloss.Width(b) {
				t.Fatalf("misaligned %q at %d cells:\n%s\n%s", pair, width, speed, total)
			}
		}
	}
}

func TestMetricColumnsKeepUnitsAtLargeValues(t *testing.T) {
	for _, n := range []int64{0, (1 << 20) - 1, 12345 << 20, math.MaxInt64} {
		for _, width := range []int{28, 29, 30, 80, 116} {
			m := metricsFor(tunnel.Snapshot{UploadSpeed: n, DownloadBytes: n}, width)
			want := 2*min(metricWidth, (width-len(metricGap))/2) + len(metricGap)
			for _, line := range []string{m.rates, m.totals} {
				if lipgloss.Width(line) != want || strings.Contains(line, "\n") {
					t.Fatalf("width %d, value %d: %q", width, n, ansi.Strip(line))
				}
			}
			if !strings.HasSuffix(ansi.Strip(m.rates), " KB/s") || !strings.Contains(ansi.Strip(m.totals), "RX") {
				t.Fatalf("lost download column: %q / %q", ansi.Strip(m.rates), ansi.Strip(m.totals))
			}
		}
	}
}

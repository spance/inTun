package tunnels

import (
	"fmt"
	"strconv"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tunnel"
)

const (
	metricWidth     = 14
	metricGap       = "  "
	metricPairWidth = 2*metricWidth + len(metricGap)
)

type tunnelMetrics struct {
	latency, rates, totals string
}

func metricsFor(t tunnel.Snapshot, width int) tunnelMetrics {
	var m tunnelMetrics
	if t.LatencyKnown {
		m.latency = theme.MutedStyle.Render(fmt.Sprintf("RTT %dms", t.Latency.Milliseconds()))
	}
	col := min(metricWidth, (width-len(metricGap))/2)
	m.rates = metricField("↑ ", t.UploadSpeed, "/s", theme.AccentStyle, col) + metricGap +
		metricField("↓ ", t.DownloadSpeed, "/s", theme.RemoteStyle, col)
	m.totals = metricField("TX", t.UploadBytes, "  ", theme.AccentStyle, col) + metricGap +
		metricField("RX", t.DownloadBytes, "  ", theme.RemoteStyle, col)
	return m
}

// Both rows reserve two cells for the label and four for the unit. The
// decimal point stays put when KB becomes MB or the /s suffix disappears.
func metricField(label string, value int64, suffix string, style lipgloss.Style, width int) string {
	n, unit := components.ScaledBytes(value)
	room := width - len("TX  KB/s")
	number := strconv.FormatFloat(n, 'f', 2, 64)
	for precision := 1; len(number) > room && precision >= 0; precision-- {
		number = strconv.FormatFloat(n, 'f', precision, 64)
	}
	if len(number) > room {
		number = strconv.FormatFloat(n, 'e', 0, 64)
	}
	ink := theme.MutedStyle
	if value > 0 {
		ink = theme.ShortcutStyle
	}
	return style.Bold(true).Render(label) + ink.Render(fmt.Sprintf(" %*s", room, number)) +
		theme.MutedStyle.Render(" "+unit+suffix)
}

func (m tunnelMetrics) lines(width int) []string {
	if lipgloss.Width(m.rates)+lipgloss.Width(m.totals)+2 <= width {
		return []string{components.SplitLine(m.rates, m.totals, width)}
	}
	return []string{m.rates, m.totals}
}

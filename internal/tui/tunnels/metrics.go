package tunnels

import (
	"fmt"
	"strings"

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
	// Speed and total share a column per direction; never clip the RX unit.
	col := min(metricWidth, (width-len(metricGap))/2)
	field := func(label string, value int64, rate bool, style lipgloss.Style) string {
		unit := ""
		if rate {
			unit = "/s"
		}
		room := col - lipgloss.Width(label) - len(unit) - 1
		number := components.BytesWithin(value, room)
		return style.Bold(true).Render(label) + theme.MutedStyle.Render(strings.Repeat(" ", max(1, room-len(number)+1))+number+unit)
	}
	m.rates = field("↑", t.UploadSpeed, true, theme.AccentStyle) + metricGap + field("↓", t.DownloadSpeed, true, theme.RemoteStyle)
	m.totals = field("TX", t.UploadBytes, false, theme.AccentStyle) + metricGap + field("RX", t.DownloadBytes, false, theme.RemoteStyle)
	return m
}

func (m tunnelMetrics) lines(width int) []string {
	if lipgloss.Width(m.rates)+lipgloss.Width(m.totals)+2 <= width {
		return []string{components.SplitLine(m.rates, m.totals, width)}
	}
	return []string{m.rates, m.totals}
}

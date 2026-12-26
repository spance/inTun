package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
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
		m.latency = mutedStyle.Render(fmt.Sprintf("RTT %dms", t.Latency.Milliseconds()))
	}
	// Speed and total share a column per direction; never clip the RX unit.
	col := min(metricWidth, (width-len(metricGap))/2)
	field := func(label string, value int64, rate bool, style lipgloss.Style) string {
		unit := ""
		if rate {
			unit = "/s"
		}
		room := col - lipgloss.Width(label) - len(unit) - 1
		number := bytesWithin(value, room)
		return style.Bold(true).Render(label) + mutedStyle.Render(strings.Repeat(" ", max(1, room-len(number)+1))+number+unit)
	}
	m.rates = field("↑", t.UploadSpeed, true, accentStyle) + metricGap + field("↓", t.DownloadSpeed, true, remoteStyle)
	m.totals = field("TX", t.UploadBytes, false, accentStyle) + metricGap + field("RX", t.DownloadBytes, false, remoteStyle)
	return m
}

func (m tunnelMetrics) lines(width int) []string {
	if lipgloss.Width(m.rates)+lipgloss.Width(m.totals)+2 <= width {
		return []string{splitLine(m.rates, m.totals, width)}
	}
	return []string{m.rates, m.totals}
}

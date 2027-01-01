package tunnels

import (
	"fmt"
	"strconv"
	"time"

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
	if t.Status == tunnel.StatusRunning && t.LatencyKnown {
		label := fmt.Sprintf("RTT %dms", t.Latency.Milliseconds())
		if t.Latency >= 100*time.Second {
			label = "RTT >=100s" // Keep even an outlier inside the 11-cell inline field.
		}
		m.latency = latencyStyle(t.Latency).Render(label)
	}
	col := min(metricWidth, (width-len(metricGap))/2)
	tx, rx := theme.AccentStyle, theme.RemoteStyle
	if t.Status != tunnel.StatusRunning {
		tx, rx = theme.MutedStyle, theme.MutedStyle
	}
	m.rates = metricField("↑ ", t.UploadSpeed, "/s", tx, col) + metricGap +
		metricField("↓ ", t.DownloadSpeed, "/s", rx, col)
	m.totals = metricField("TX", t.UploadBytes, "  ", tx, col) + metricGap +
		metricField("RX", t.DownloadBytes, "  ", rx, col)
	return m
}

// detailColumns reserves the right side of both lines before fitting the name
// and route. An empty route suffix moves traffic below the endpoints.
func (m tunnelMetrics) detailColumns(width int, status string) (heading, route string) {
	const (
		qualityWidth = 12 // Padded "Connecting", the widest badge.
		inlineWidth  = components.InlineRouteWidth + len(metricGap) + metricPairWidth
	)
	switch {
	case width >= inlineWidth+len(metricGap)+qualityWidth:
		badge := lipgloss.PlaceHorizontal(qualityWidth, lipgloss.Center, status)
		rtt := lipgloss.PlaceHorizontal(qualityWidth, lipgloss.Center, m.latency)
		return badge + metricGap + m.rates, rtt + metricGap + m.totals
	case width >= inlineWidth:
		rtt := lipgloss.PlaceHorizontal(11, lipgloss.Right, m.latency)
		return status + metricGap + rtt + metricGap + m.rates, m.totals
	case width >= 44 && m.latency != "":
		return m.latency + metricGap + status, ""
	default:
		return status, ""
	}
}

func latencyStyle(rtt time.Duration) lipgloss.Style {
	switch {
	case rtt >= 500*time.Millisecond:
		return theme.DangerStyle
	case rtt >= 150*time.Millisecond:
		return theme.WarningStyle
	default:
		return theme.MutedStyle
	}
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

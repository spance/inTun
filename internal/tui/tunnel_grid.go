package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tunnel"
)

// All rows share the same geometry. Below 84 cells the route gets a
// separate line; below 54 it gets two, including for short addresses.
type tunnelGrid struct {
	name, route, rowHeight int
	rtt, speeds            bool
}

func newTunnelGrid(width int) tunnelGrid {
	const fixed = 2 + 12 // cursor, status and spacing
	g := tunnelGrid{rowHeight: 1, rtt: width >= 98, speeds: width >= 130}
	available := width - fixed
	if width < 84 {
		g.rowHeight = 2
		if width < 54 {
			g.rowHeight++
		}
		g.name, g.route = available, width-2
		return g
	}
	if g.rtt {
		available -= 10
	}
	if g.speeds {
		available -= metricPairWidth + 2
	}
	g.name = min(34, available/4)
	g.route = available - g.name
	return g
}

func (g tunnelGrid) pageSize(height int) int {
	return max(1, (height-2)/g.rowHeight)
}

func (g tunnelGrid) heading() string {
	line := "  " + fitLine("Tunnel", g.name) + fitLine("State", 12)
	if g.rowHeight == 1 {
		line += fitLine("Route", g.route)
	}
	if g.rtt {
		line += "       RTT"
	}
	if g.speeds {
		line += "  " + fitLine("Upload", metricWidth) + metricGap + "Download"
	}
	return eyebrowStyle.Render(line)
}

func (g tunnelGrid) row(t tunnel.Snapshot, selected bool) string {
	marker, style := "  ", shortcutStyle
	if selected {
		marker, style = accentStyle.Bold(true).Render("› "), selectedStyle
	}
	id := fmt.Sprintf("#%d ", t.ID)
	name := id + truncateMiddle(t.Name, g.name-len(id)-1)
	state := lipgloss.NewStyle().Foreground(statusColor(t.Status)).Bold(selected).Render(t.Status.String())
	line := marker + style.Render(fitLine(name, g.name)) + fitLine(state, 12)
	route := routeLines(t, g.route)
	if g.rowHeight > 1 {
		return line + "\n  " + strings.Join(route, "\n  ") + strings.Repeat("\n", g.rowHeight-1-len(route))
	}
	line += fitLine(route[0], g.route)
	if g.rtt {
		value := "-"
		if t.LatencyKnown {
			value = fmt.Sprintf("%dms", t.Latency.Milliseconds())
		}
		line += mutedStyle.Render(lipgloss.PlaceHorizontal(10, lipgloss.Right, value))
	}
	if g.speeds {
		line += "  " + metricsFor(t, metricPairWidth).rates
	}
	return line
}

func (l *tunnelList) table(frame tunnelFrame, width, height int) string {
	grid := newTunnelGrid(width)
	rows := grid.pageSize(height)
	cursor := selection{index: frame.selected, offset: l.offset}
	cursor.fit(len(frame.items), rows)
	var b strings.Builder
	b.WriteString(frame.summary(width))
	b.WriteByte('\n')
	b.WriteString(grid.heading())
	for i := cursor.offset; i < min(len(frame.items), cursor.offset+rows); i++ {
		b.WriteByte('\n')
		b.WriteString(grid.row(frame.items[i], i == cursor.index))
	}
	b.WriteByte('\n')
	return b.String()
}

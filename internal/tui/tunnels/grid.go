package tunnels

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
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
	line := "  " + components.FitLine("Tunnel", g.name) + components.FitLine("State", 12)
	if g.rowHeight == 1 {
		line += components.FitLine("Route", g.route)
	}
	if g.rtt {
		line += "       RTT"
	}
	if g.speeds {
		line += "  " + components.FitLine("Upload", metricWidth) + metricGap + "Download"
	}
	return theme.EyebrowStyle.Render(line)
}

func (g tunnelGrid) row(t tunnel.Snapshot, selected bool) string {
	marker, style := "  ", theme.ShortcutStyle
	if selected {
		marker, style = theme.CursorStyle.Render("› "), theme.SelectedStyle
	} else if t.Status == tunnel.StatusStopped {
		style = theme.MutedStyle
	}
	id := fmt.Sprintf("#%d ", t.ID)
	name := id + components.TruncateMiddle(t.Name, g.name-len(id)-1)
	state := lipgloss.NewStyle().Foreground(statusColor(t.Status)).Bold(selected).Render(t.Status.String())
	line := marker + style.Render(components.FitLine(name, g.name)) + components.FitLine(state, 12)
	route := components.RouteLines(t.Forward, g.route)
	if g.rowHeight > 1 {
		return line + "\n  " + strings.Join(route, "\n  ") + strings.Repeat("\n", g.rowHeight-1-len(route))
	}
	line += components.FitLine(route[0], g.route)
	if g.rtt {
		value := "-"
		if t.LatencyKnown {
			value = fmt.Sprintf("%dms", t.Latency.Milliseconds())
		}
		line += latencyStyle(t.Latency).Render(lipgloss.PlaceHorizontal(10, lipgloss.Right, value))
	}
	if g.speeds {
		line += "  " + metricsFor(t, metricPairWidth).rates
	}
	return line
}

func (l *List) table(frame Frame, width, height int) string {
	grid := newTunnelGrid(width)
	rows := grid.pageSize(height)
	cursor := components.Selection{Index: frame.selected, Offset: l.offset}
	cursor.Fit(len(frame.items), rows)
	var b strings.Builder
	b.WriteString(frame.Summary(width))
	b.WriteByte('\n')
	b.WriteString(grid.heading())
	for i := cursor.Offset; i < min(len(frame.items), cursor.Offset+rows); i++ {
		b.WriteByte('\n')
		b.WriteString(grid.row(frame.items[i], i == cursor.Index))
	}
	b.WriteByte('\n')
	return b.String()
}

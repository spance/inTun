package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tunnel"
)

type tunnelControls interface {
	List() []tunnel.Snapshot
	Stop(int) error
	Restart(int) error
	Delete(int) error
}

type tunnelList struct {
	controls tunnelControls
	selected int
	history  map[int][]int64
	viewport viewport.Model
}

func newTunnelList(controls tunnelControls) tunnelList {
	v := viewport.New()
	v.FillHeight = false
	return tunnelList{controls: controls, viewport: v}
}

// A frame keeps the summary, selected row and shortcuts on the same snapshot.
type tunnelFrame struct {
	items    []tunnel.Snapshot
	selected int
}

func (l *tunnelList) frame() tunnelFrame {
	return tunnelFrame{items: l.controls.List(), selected: l.selected}
}

func (f tunnelFrame) current() (tunnel.Snapshot, bool) {
	if f.selected < 0 || f.selected >= len(f.items) {
		return tunnel.Snapshot{}, false
	}
	return f.items[f.selected], true
}

func (f tunnelFrame) liveCount() int {
	n := 0
	for _, item := range f.items {
		if item.Status == tunnel.StatusRunning || item.Status == tunnel.StatusConnecting {
			n++
		}
	}
	return n
}

func (l *tunnelList) view(frame tunnelFrame, width, height int) string {
	if height <= 0 {
		return ""
	}
	if len(frame.items) == 0 {
		empty := panelStyle(width, 5, false).Render(lipgloss.Place(0, 3, lipgloss.Center, lipgloss.Center, mutedStyle.Render("No tunnels active. Press 'c' to create one.")))
		return lipgloss.NewStyle().MaxHeight(height).Render(empty) + "\n"
	}
	if width >= 62 {
		width -= 2
	}
	selected := max(0, min(frame.selected, len(frame.items)-1))
	focused := l.renderRow(frame.items[selected], width, true)
	summary := frame.summary(width)
	if rows := lipgloss.Height(summary); height-rows >= lipgloss.Height(focused) {
		summary += "\n"
		height -= rows
	} else {
		summary = ""
	}

	rows := visibleTunnelRows(len(frame.items), selected, height, func(i int) string {
		if i == selected {
			return focused
		}
		return l.renderRow(frame.items[i], width, false)
	})
	viewport := l.viewport
	viewport.SetWidth(width)
	viewport.SetHeight(min(height, lipgloss.Height(rows)))
	viewport.SetContent(rows)
	return summary + viewport.View() + "\n"
}

// Three detail lines and two borders, plus optional error details.
const minTunnelRows = 5

// Start with the selected row. Measure only its neighbors; error rows can
// have different heights. The separator belongs to the list, not the row.
func visibleTunnelRows(count, selected, height int, render func(int) string) string {
	if count == 0 || selected < 0 || selected >= count || height <= 0 {
		return ""
	}
	rows := []string{render(selected)}
	remaining := height - lipgloss.Height(rows[0])
	add := func(i int) bool {
		row := render(i)
		size := lipgloss.Height(row) + 1
		if size > remaining {
			return false
		}
		rows = append(rows, row)
		remaining -= size
		return true
	}
	for i := selected - 1; i >= 0 && remaining > minTunnelRows; i-- {
		if !add(i) {
			break
		}
	}
	slices.Reverse(rows)
	for i := selected + 1; i < count && remaining > minTunnelRows; i++ {
		if !add(i) {
			break
		}
	}
	return strings.Join(rows, "\n\n")
}

func (f tunnelFrame) summary(width int) string {
	var running, connecting, stopped, errored int
	var tx, rx int64
	for _, t := range f.items {
		switch t.Status {
		case tunnel.StatusRunning:
			running++
		case tunnel.StatusConnecting:
			connecting++
		case tunnel.StatusStopped:
			stopped++
		case tunnel.StatusError:
			errored++
		}
		tx += t.UploadBytes
		rx += t.DownloadBytes
	}
	cards := []string{
		metricPill("ALL", fmt.Sprintf("%d", len(f.items)), accentStyle, false),
		metricPill("RUN", fmt.Sprintf("%d", running), successStyle, running > 0),
		metricPill("CONN", fmt.Sprintf("%d", connecting), warningStyle, connecting > 0),
		metricPill("ERR", fmt.Sprintf("%d", errored), dangerStyle, errored > 0),
		metricPill("STOP", fmt.Sprintf("%d", stopped), mutedStyle, false),
	}
	left := lipgloss.JoinHorizontal(lipgloss.Center, cards...)
	right := metricPill("FLOW", formatTotal(tx, "TX")+"  "+formatTotal(rx, "RX"), accentStyle, false)
	innerWidth := width - 2
	if innerWidth < 1 {
		innerWidth = width
	}
	gapWidth := innerWidth - lipgloss.Width(left) - lipgloss.Width(right)
	if gapWidth < 1 {
		gapWidth = 1
	}
	body := left + strings.Repeat(" ", gapWidth) + right
	if lipgloss.Width(body) > innerWidth {
		body = truncateANSI(body, innerWidth)
	}
	return lipgloss.NewStyle().
		Width(width).
		Border(uiBorder(), false, false, true, false).
		BorderForeground(colorMuted).
		PaddingBottom(1).
		Render(body)
}

func metricPill(label, value string, valueStyle lipgloss.Style, emphasized bool) string {
	style := lipgloss.NewStyle().
		Background(colorPanel).
		Padding(0, 1).
		MarginRight(1)
	if emphasized {
		style = style.Background(colorGlass)
	}
	return style.Render(eyebrowStyle.Render(label) + " " + valueStyle.Bold(true).Render(value))
}

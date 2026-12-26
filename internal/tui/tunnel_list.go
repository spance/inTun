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
	compact  bool
	offset   int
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
	compact  bool
}

func (l *tunnelList) frame() tunnelFrame {
	return tunnelFrame{items: l.controls.List(), selected: l.selected, compact: l.compact}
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
	if frame.compact {
		return l.table(frame, width, height)
	}
	selected := max(0, min(frame.selected, len(frame.items)-1))
	focused := l.renderRow(frame.items[selected], width, height, true)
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
		return l.renderRow(frame.items[i], width, height, false)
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
	var b strings.Builder
	b.WriteByte(' ')
	add := func(label string, value int, style lipgloss.Style) {
		part := eyebrowStyle.Render(label+" ") + style.Bold(true).Render(fmt.Sprint(value))
		if lipgloss.Width(b.String())+lipgloss.Width(part)+2 <= width {
			b.WriteString(part)
			b.WriteString("  ")
		}
	}
	add("ALL", len(f.items), shortcutStyle)
	add("RUN", running, successStyle)
	add("ERR", errored, dangerStyle)
	add("CONN", connecting, warningStyle)
	add("STOP", stopped, mutedStyle)
	left := b.String()
	totals := mutedStyle.Render("TX ") + accentStyle.Render(formatBytes(tx)) + mutedStyle.Render("   RX ") + remoteStyle.Render(formatBytes(rx)) + " "
	if lipgloss.Width(left)+lipgloss.Width(totals) <= width {
		return splitLine(left, totals, width)
	}
	return left
}

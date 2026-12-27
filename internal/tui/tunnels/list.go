package tunnels

import (
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tunnel"
)

// Controls is the subset of tunnel operations available to the list.
type Controls interface {
	List() []tunnel.Snapshot
	Stop(int) error
	Restart(int) error
	Delete(int) error
}

// List shares selection and traffic history across both layouts.
type List struct {
	controls Controls
	selected int
	compact  bool
	offset   int
	history  map[int][]int64
	viewport viewport.Model
}

// New binds the list to a snapshot source and its lifecycle controls.
func New(controls Controls) List {
	v := viewport.New()
	v.FillHeight = false
	return List{controls: controls, viewport: v}
}

// Frame keeps the summary, selected row and shortcuts on the same snapshot.
type Frame struct {
	items    []tunnel.Snapshot
	selected int
	compact  bool
}

// Frame takes a single snapshot for rendering or dispatch.
func (l *List) Frame() Frame {
	return Frame{items: l.controls.List(), selected: l.selected, compact: l.compact}
}

// Current returns the selected tunnel, if still present.
func (f Frame) Current() (tunnel.Snapshot, bool) {
	if f.selected < 0 || f.selected >= len(f.items) {
		return tunnel.Snapshot{}, false
	}
	return f.items[f.selected], true
}

// LiveCount counts runs that would be interrupted on exit.
func (f Frame) LiveCount() int {
	n := 0
	for _, item := range f.items {
		if item.Status == tunnel.StatusRunning || item.Status == tunnel.StatusConnecting {
			n++
		}
	}
	return n
}

// View lays out the selected row first and renders only its visible neighbors.
func (l *List) View(frame Frame, width, height int) string {
	if height <= 0 {
		return ""
	}
	if len(frame.items) == 0 {
		empty := theme.Panel(width, 5, false).Render(lipgloss.Place(0, 3, lipgloss.Center, lipgloss.Center, theme.MutedStyle.Render("No tunnels active. Press 'c' to create one.")))
		return lipgloss.NewStyle().MaxHeight(height).Render(empty) + "\n"
	}
	if frame.compact {
		return l.table(frame, width, height)
	}
	selected := max(0, min(frame.selected, len(frame.items)-1))
	focused := l.renderRow(frame.items[selected], width, height, true)
	summary := frame.Summary(width)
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

// Summary aggregates all tunnels, not just visible rows.
func (f Frame) Summary(width int) string {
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

	// Each segment paints its own background: an ANSI reset after a colored
	// value must not leave gaps in the strip.
	field := func(label, value string, style lipgloss.Style) string {
		return theme.BarStyle.Render(label+" ") + style.Background(theme.ColorSurface).Bold(true).Render(value)
	}
	count := func(label string, n int, style lipgloss.Style) string {
		if n == 0 {
			style = theme.MutedStyle
		}
		return field(label, strconv.Itoa(n), style)
	}
	counts := []string{
		count("ALL", len(f.items), theme.SelectedStyle),
		count("RUN", running, theme.SuccessStyle),
		count("ERR", errored, theme.DangerStyle),
		count("CONN", connecting, theme.WarningStyle),
		count("STOP", stopped, theme.MutedStyle),
	}
	totals := field("TX", components.FormatBytes(tx), theme.AccentStyle) + theme.BarStyle.Render("   ") + field("RX", components.FormatBytes(rx), theme.RemoteStyle)
	return renderSummaryBar(width, counts, totals)
}

func renderSummaryBar(width int, counts []string, totals string) string {
	// Reserve both traffic totals and a two-cell gap before adding dividers.
	totalWidth := lipgloss.Width(totals)
	spare := width - totalWidth - 2
	for _, count := range counts {
		spare -= lipgloss.Width(count)
	}
	gutter, sep := " ", "  "
	switch gaps := len(counts) - 1; {
	case spare >= 4+5*gaps:
		gutter, sep = "  ", "  │  "
	case spare >= 2+3*gaps:
		sep = " │ "
	}
	gap := theme.BarStyle.Foreground(theme.ColorRule).Render(sep)
	remaining := width - 2*len(gutter)
	var b strings.Builder
	b.WriteString(theme.BarStyle.Render(gutter))
	for i, part := range counts {
		if i > 0 {
			part = gap + part
		}
		cells := lipgloss.Width(part)
		if cells > remaining {
			break
		}
		b.WriteString(part)
		remaining -= cells
	}
	if totalWidth+2 <= remaining {
		remaining -= totalWidth
	} else {
		totals = ""
	}
	b.WriteString(theme.BarStyle.Render(strings.Repeat(" ", max(0, remaining))))
	b.WriteString(totals)
	b.WriteString(theme.BarStyle.Render(gutter))
	return b.String()
}

// Select focuses a zero-based row in an existing snapshot.
func (l *List) Select(index int) { l.selected = max(0, index) }

// Index returns the zero-based row selected in either layout.
func (l *List) Index() int { return l.selected }

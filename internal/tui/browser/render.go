package browser

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

// Render draws only visible entries, falling back to the focused panel when narrow.
func (p Frame) Render() string {
	width := p.Width
	layout := p.Layout()
	height := layout.ListRows + sftpPanelRowsAroundList
	var b strings.Builder
	switch {
	case layout.compact:
		panel := p.ActivePanel()
		label := p.Focus.label() + "  "
		b.WriteString(p.Focus.tone().Render(label) + renderBreadcrumb(panel.Dir, width-len(label), true))
		for row := range layout.ListRows {
			b.WriteByte('\n')
			b.WriteString(renderSFTPEntryLine(panel.Entries, panel.Cursor.Offset+row, panel.Cursor.Index, width, true))
		}
	case p.Width < 90:
		b.WriteString(p.renderPanel(p.Focus, width, height))
	default:
		leftWidth := (width - 1) / 2
		left := p.renderPanel(Local, leftWidth, height)
		right := p.renderPanel(Remote, width-1-leftWidth, height)
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right))
	}
	b.WriteByte('\n')
	if layout.detail {
		b.WriteString(p.renderSFTPSelectedDetail(width))
		b.WriteByte('\n')
	}
	p.renderDrawers(&b, width, layout)
	return b.String()
}

func (s Side) tone() lipgloss.Style {
	if s == Remote {
		return theme.RemoteStyle
	}
	return theme.AccentStyle
}

func renderBreadcrumb(path string, width int, focused bool) string {
	text := formatSFTPBreadcrumb(path, width)
	leaf := theme.EyebrowStyle
	if focused {
		leaf = theme.SelectedStyle
	}
	if i := strings.LastIndex(text, " / "); i >= 0 {
		return theme.MutedStyle.Render(text[:i+3]) + leaf.Render(text[i+3:])
	}
	return leaf.Render(text)
}

func (m Frame) renderPanel(side Side, width, height int) string {
	panel := m.Panels[side]
	label, dir, files, focused := side.label(), panel.Dir, panel.Entries, m.Focus == side
	var b strings.Builder

	innerWidth := max(1, width-4)
	visibleHeight := max(1, height-sftpPanelRowsAroundList)
	cursor := panel.Cursor.Index
	scroll := panel.Cursor.Offset
	totalEntries := len(files) + 1
	count := sftpPanelRangeLabel(len(files), scroll, visibleHeight)
	labelStyle := theme.EyebrowStyle.Padding(0, 1)
	countStyle := theme.MutedStyle
	focusColor := side.tone().GetForeground()
	if focused {
		labelStyle = theme.Badge(focusColor)
		countStyle = side.tone()
	}
	titleLeft := labelStyle.Render(label)
	countWidth := max(1, innerWidth-lipgloss.Width(titleLeft))
	title := components.SplitLine(titleLeft, countStyle.Render(components.TruncateMiddle(count, countWidth-1)), innerWidth)
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(renderBreadcrumb(dir, innerWidth, focused))
	b.WriteString("\n")
	columns := columnsFor(innerWidth - 4) // cursor and scroll track
	b.WriteString(columns.header())

	for row := range visibleHeight {
		b.WriteByte('\n')
		idx := scroll + row
		if entry, ok := sftpEntryViewAt(files, idx); ok {
			b.WriteString(columns.row(entry, idx == cursor, focused))
		} else {
			b.WriteString(strings.Repeat(" ", innerWidth-2))
		}
		b.WriteByte(' ')
		b.WriteString(renderSFTPScrollMarker(row, visibleHeight, totalEntries, scroll, countStyle))
	}
	style := theme.Panel(width, height, false).BorderForeground(theme.ColorSurface)
	if focused {
		style = style.BorderForeground(focusColor)
	}
	return style.Render(b.String())
}

func renderSFTPEntryLine(files []sftp.FileEntry, i, cursor, width int, focused bool) string {
	entry, ok := sftpEntryViewAt(files, i)
	if !ok {
		return ""
	}
	return columnsFor(width-6).row(entry, i == cursor, focused)
}

func (m Frame) renderSFTPSelectedDetail(width int) string {
	if width < 1 {
		width = 1
	}
	panel := m.ActivePanel()
	inner := max(1, width-2)
	direction := ""
	browsing := !m.Transferring && !m.Loading && m.Drawer.Kind == 0
	if entry, ok := panel.Selected(); browsing && ok && (entry.IsDir || entry.Mode.IsRegular()) && inner >= 64 {
		direction = theme.RemoteStyle.Bold(true).Render("   UPLOAD -> REMOTE")
		if m.Focus == Remote {
			direction = theme.AccentStyle.Bold(true).Render("   DOWNLOAD -> LOCAL")
		}
	}
	body := renderSFTPSelectedDetail(m.Focus, panel.Dir, panel.Entries, panel.Cursor.Index, inner-lipgloss.Width(direction)) + direction
	return components.Surface(" "+body+" ", width, theme.ColorSurface)
}

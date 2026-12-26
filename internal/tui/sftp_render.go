package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
)

func (p filePage) view() string {
	width := p.width
	layout := p.layout()
	height := layout.listRows + sftpPanelRowsAroundList
	var b strings.Builder
	switch {
	case layout.compact:
		panel := p.activePanel()
		label := p.focus.label() + "  "
		b.WriteString(accentStyle.Render(label) + mutedStyle.Render(formatSFTPBreadcrumb(panel.dir, width-len(label))))
		for row := range layout.listRows {
			b.WriteByte('\n')
			b.WriteString(renderSFTPEntryLine(panel.files, panel.cursor.offset+row, panel.cursor.index, width, true))
		}
	case p.width < 90:
		b.WriteString(p.renderPanel(p.focus, width, height))
	default:
		leftWidth := (width - 1) / 2
		left := p.renderPanel(local, leftWidth, height)
		right := p.renderPanel(remote, width-1-leftWidth, height)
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

func (m filePage) renderPanel(side fileSide, width, height int) string {
	panel := m.panels[side]
	label, dir, files, focused := side.label(), panel.dir, panel.files, m.focus == side
	var b strings.Builder

	innerWidth := max(1, width-4)
	visibleHeight := max(1, height-sftpPanelRowsAroundList)
	cursor := panel.cursor.index
	scroll := panel.cursor.offset
	totalEntries := len(files) + 1
	rangeText := sftpPanelRangeLabel(len(files), scroll, visibleHeight)
	labelStyle := eyebrowStyle.Padding(0, 1)
	countStyle := mutedStyle
	pathStyle := mutedStyle
	focusColor := colorAccent
	if side == remote {
		focusColor = colorRemote
	}
	if focused {
		labelStyle = labelStyle.Background(focusColor).Foreground(colorPanel)
		countStyle = countStyle.Foreground(focusColor)
		pathStyle = shortcutStyle
	}
	titleLeft := labelStyle.Render(label)
	countWidth := max(1, innerWidth-lipgloss.Width(titleLeft))
	count := fmt.Sprintf("%d items · %s", len(files), rangeText)
	if lipgloss.Width(count) >= countWidth {
		count = rangeText
	}
	title := splitLine(titleLeft, countStyle.Render(truncate(count, countWidth-1)), innerWidth)
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(pathStyle.Render(formatSFTPBreadcrumb(dir, innerWidth)))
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
		b.WriteString(renderSFTPScrollMarker(row, visibleHeight, totalEntries, scroll, focused))
	}
	style := panelStyle(width, height, false).BorderForeground(colorSurface)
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

func (m filePage) renderSFTPSelectedDetail(width int) string {
	if width < 1 {
		width = 1
	}
	panel := m.activePanel()
	inner := max(1, width-2)
	direction := ""
	if _, ok := panel.selected(); ok && inner >= 64 {
		direction = remoteStyle.Bold(true).Render("   UPLOAD -> REMOTE")
		if m.focus == remote {
			direction = accentStyle.Bold(true).Render("   DOWNLOAD -> LOCAL")
		}
	}
	body := renderSFTPSelectedDetail(m.focus.label(), panel.dir, panel.files, panel.cursor.index, inner-lipgloss.Width(direction)) + direction
	return lipgloss.NewStyle().
		Width(width).
		Background(colorSurface).
		Padding(0, 1).
		Render(body)
}

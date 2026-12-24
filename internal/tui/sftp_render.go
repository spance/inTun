package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
)

func (p filePage) view() string {
	width := p.width - 2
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
			b.WriteString(renderSFTPEntryLine(panel.files, panel.cursor.offset+row, panel.cursor.index, width+4, true))
		}
	case p.width < 90:
		b.WriteString(p.renderPanel(p.focus, width, height))
	default:
		panelWidth := (width - 1) / 2
		left := p.renderPanel(local, panelWidth, height)
		right := p.renderPanel(remote, panelWidth, height)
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
	labelStyle := lipgloss.NewStyle().
		Foreground(colorMuted).
		Bold(true)
	countStyle := mutedStyle
	if focused {
		labelStyle = labelStyle.
			Background(colorAccent).
			Foreground(colorPanel).
			Padding(0, 1)
		countStyle = accentStyle
	}
	titleLeft := labelStyle.Render(label)
	countWidth := max(1, innerWidth-lipgloss.Width(titleLeft))
	count := fmt.Sprintf("%d items · %s", len(files), rangeText)
	if lipgloss.Width(count) >= countWidth {
		count = rangeText
	}
	title := titleLeft + lipgloss.PlaceHorizontal(countWidth, lipgloss.Right, countStyle.Render(truncate(count, countWidth-1)))
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render(formatSFTPBreadcrumb(dir, innerWidth)))
	b.WriteString("\n")
	b.WriteString(lineStyle.Render(strings.Repeat("─", innerWidth)))

	for row := range visibleHeight {
		b.WriteByte('\n')
		if i := scroll + row; i < totalEntries {
			b.WriteString(renderSFTPEntryLine(files, i, cursor, max(1, width-2), focused))
		} else {
			b.WriteString(strings.Repeat(" ", max(1, width-6)))
		}
		b.WriteByte(' ')
		b.WriteString(renderSFTPScrollMarker(row, visibleHeight, totalEntries, scroll, focused))
	}

	return panelStyle(width, height, focused).Render(b.String())
}

func renderSFTPEntryLine(files []sftp.FileEntry, i, cursor, width int, focused bool) string {
	entry, ok := sftpEntryViewAt(files, i)
	if !ok {
		return ""
	}

	prefix := "  "
	if i == cursor {
		prefix = "› "
	}

	targetWidth := max(1, width-4)
	leading := prefix
	leadingWidth := lipgloss.Width(leading)
	line := leading + renderSFTPEntryColumns(entry, targetWidth-leadingWidth)

	linePad := targetWidth - lipgloss.Width(line)
	if linePad > 0 {
		line += strings.Repeat(" ", linePad)
	}

	if i == cursor && focused {
		return lipgloss.NewStyle().
			Foreground(colorSelected).
			Background(colorPanelHi).
			Bold(true).
			Render(line)
	}
	if i == cursor {
		if entry.isDir {
			return lipgloss.NewStyle().Foreground(colorMuted).Render(line)
		} else {
			return inactiveStyle.Render(line)
		}
	}
	if entry.isDir {
		return dirStyle.Render(line)
	}
	return shortcutStyle.Render(line)
}

func (m filePage) renderSFTPSelectedDetail(width int) string {
	if width < 1 {
		width = 1
	}
	panel := m.activePanel()
	body := renderSFTPSelectedDetail(m.focus.label(), panel.dir, panel.files, panel.cursor.index, max(1, width-2))
	return lipgloss.NewStyle().
		Width(width).
		Background(colorSurface).
		Padding(0, 1).
		Render(body)
}

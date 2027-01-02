package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tui/tunnels"
)

func (m *Model) helpItems() []key.Binding {
	var frame tunnels.Frame
	if m.screen == components.ScreenMain {
		frame = m.list.Frame()
	}
	items := m.commands(frame)
	if m.screen == components.ScreenSFTP && !m.files.operation.active && m.files.Drawer.Kind == 0 {
		items = append(items, fileKeys.Parent)
		if !m.files.transfer.active {
			items = append(items, fileKeys.Refresh)
		}
	}
	for _, item := range items {
		if item.Help().Key == "↑↓" {
			items = append(items, components.Binding("PgUp/Dn", "Page"), components.Binding("Home/End", "First / last"))
			break
		}
	}
	return items
}

func (m *Model) handleHelpKey(name string) {
	switch name {
	case "?", "esc", "q", "enter":
		m.showHelp = false
	default:
		page := m.helpLayout(components.RenderWidth(m.width))
		m.modalOffset = scrollOffset(name, m.modalOffset, page.total(), page.visible)
	}
}

func scrollOffset(name string, offset, total, rows int) int {
	cursor := components.Selection{Index: offset}
	cursor.Navigate(name, max(1, total-rows+1), rows)
	return cursor.Index
}

type helpPage struct {
	layout       components.ModalLayout
	items        []key.Binding
	version      []string
	visible      int
	scrollHeader bool
}

func (p helpPage) total() int {
	if p.scrollHeader {
		return len(p.version) + 1 + len(p.items)
	}
	return len(p.items)
}

func (m *Model) helpLayout(width int) helpPage {
	version := components.SafeInline(m.version)
	layout := components.MeasureModal(width, components.RenderHeight(m.height), 40, lipgloss.Width(version))
	page := helpPage{items: m.helpItems(), layout: layout}
	if version != "" {
		page.version = strings.Split(ansi.HardwrapWc(version, layout.Columns, true), "\n")
	}
	page.visible = layout.Rows - len(page.version) - 2 // Keys heading and close hint.
	if page.visible < 1 {
		// Scroll the header too if it would otherwise hide all shortcuts.
		page.scrollHeader = true
		page.visible = max(1, layout.Rows-1)
	}
	return page
}

func (m *Model) helpView(width int) components.ModalView {
	page := m.helpLayout(width)
	total := page.total()
	start := min(m.modalOffset, max(0, total-page.visible))
	end := min(start+page.visible, total)
	spare := page.visible - total
	lines := page.heading(m.screenName(), start, end, spare)

	// Size both the list and the pinned action from all keys, not just this page.
	keyWidth := lipgloss.Width("Esc")
	for _, item := range page.items {
		keyWidth = max(keyWidth, lipgloss.Width(item.Help().Key))
	}
	row := func(key, description string) string {
		label := lipgloss.PlaceHorizontal(keyWidth+2, lipgloss.Center, key)
		return theme.KeyStyle.Render(label) + "   " + description
	}
	items := page.items
	if !page.scrollHeader {
		items = items[start:end]
	}
	for _, item := range items {
		h := item.Help()
		lines = append(lines, row(h.Key, theme.ShortcutStyle.Render(h.Desc)))
	}
	if page.scrollHeader {
		lines = lines[start:end]
	}
	if spare >= 1 {
		lines = append(lines, theme.LineStyle.Render(strings.Repeat("─", page.layout.Columns)))
	}
	lines = append(lines, row("Esc", theme.MutedStyle.Render("Close")))
	return page.layout.Render(lines)
}

func (p helpPage) heading(screen string, start, end, spare int) []string {
	width := p.layout.Columns
	var lines []string
	for _, part := range p.version {
		line := theme.MutedStyle.Render(part)
		if len(p.version) == 1 && lipgloss.Width(line)+6 <= width {
			line = lipgloss.PlaceHorizontal(width, lipgloss.Center, " "+line+" ",
				lipgloss.WithWhitespaceChars("─"), lipgloss.WithWhitespaceStyle(theme.LineStyle))
		} else {
			line = lipgloss.PlaceHorizontal(width, lipgloss.Center, line)
		}
		lines = append(lines, line)
	}
	if len(lines) > 0 && spare >= 2 {
		lines = append(lines, "")
	}
	title := theme.SelectedStyle.Render("Shortcut Keys")
	if !p.scrollHeader && spare < 0 {
		title = theme.SelectedStyle.Render("Keys") + theme.MutedStyle.Render(fmt.Sprintf("  %d-%d/%d", start+1, end, len(p.items)))
	}
	lines = append(lines, components.SplitLine(title, theme.CursorStyle.Render(screen), width))
	if spare >= 3 {
		lines = append(lines, "")
	}
	return lines
}

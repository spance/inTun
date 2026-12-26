package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

func (m *Model) helpItems() []key.Binding {
	var frame tunnelFrame
	if m.screen == ScreenMain {
		frame = m.list.frame()
	}
	items := m.commands(frame)
	if m.screen == ScreenSFTP && !m.files.operation.active && m.files.drawer.kind == 0 {
		items = append(items, fileKeys.Parent)
		if !m.files.transfer.active {
			items = append(items, fileKeys.Refresh)
		}
	}
	for _, item := range items {
		if item.Help().Key == "↑↓" {
			items = append(items, binding("PgUp/Dn", "Page"), binding("Home/End", "First / last"))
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
		m.modalOffset = scrollOffset(name, m.modalOffset, len(m.helpItems()), max(1, renderHeight(m.height)-6))
	}
}

func scrollOffset(name string, offset, total, rows int) int {
	cursor := selection{index: offset}
	cursor.navigate(name, max(1, total-rows+1), rows)
	return cursor.index
}

func (m *Model) helpView(width int) ModalView {
	items := m.helpItems()
	rows := min(len(items), max(1, renderHeight(m.height)-6))
	start := min(m.modalOffset, len(items)-rows)
	end := start + rows
	heading := "Keys  " + m.screenName()
	if rows < len(items) {
		heading = fmt.Sprintf("Keys  %d-%d/%d", start+1, end, len(items))
	}
	lines := []string{selectedStyle.Render(heading)}
	for _, item := range items[start:end] {
		h := item.Help()
		label := lipgloss.PlaceHorizontal(10, lipgloss.Left, accentStyle.Bold(true).Render(h.Key))
		lines = append(lines, label+shortcutStyle.Render(h.Desc))
	}
	lines = append(lines, mutedStyle.Render("Esc  Close"))
	return renderModal(width, strings.Join(lines, "\n"), min(width-4, 48))
}

package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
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
		m.modalOffset = scrollOffset(name, m.modalOffset, len(m.helpItems()), max(1, components.RenderHeight(m.height)-6))
	}
}

func scrollOffset(name string, offset, total, rows int) int {
	cursor := components.Selection{Index: offset}
	cursor.Navigate(name, max(1, total-rows+1), rows)
	return cursor.Index
}

func (m *Model) helpView(width int) components.ModalView {
	items := m.helpItems()
	rows := min(len(items), max(1, components.RenderHeight(m.height)-6))
	start := min(m.modalOffset, len(items)-rows)
	end := start + rows
	heading := "Keys  " + m.screenName()
	if rows < len(items) {
		heading = fmt.Sprintf("Keys  %d-%d/%d", start+1, end, len(items))
	}
	lines := []string{components.ModalTitleStyle(components.ModalInfo).Render(heading)}
	for _, item := range items[start:end] {
		h := item.Help()
		label := lipgloss.PlaceHorizontal(10, lipgloss.Left, theme.AccentStyle.Bold(true).Render(h.Key))
		lines = append(lines, label+theme.ShortcutStyle.Render(h.Desc))
	}
	lines = append(lines, theme.MutedStyle.Render("Esc  Close"))
	return components.RenderModal(width, strings.Join(lines, "\n"), min(width-4, 48))
}

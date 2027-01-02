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
	items          []key.Binding
	version        []string
	width, visible int
	scrollHeader   bool
}

func (p helpPage) total() int {
	if p.scrollHeader {
		return len(p.version) + 1 + len(p.items)
	}
	return len(p.items)
}

func (m *Model) helpLayout(width int) helpPage {
	version := components.SafeInline(m.version)
	w, inner, height := components.MeasureModal(width, components.RenderHeight(m.height), 48, lipgloss.Width(version))
	page := helpPage{items: m.helpItems(), width: w}
	if version != "" {
		page.version = strings.Split(ansi.HardwrapWc(version, inner, true), "\n")
	}
	page.visible = height - len(page.version) - 2 // Keys heading and close hint.
	if page.visible < 1 {
		// Scroll the header too if it would otherwise hide all shortcuts.
		page.scrollHeader = true
		page.visible = max(1, height-1)
	}
	return page
}

func (m *Model) helpView(width int) components.ModalView {
	page := m.helpLayout(width)
	total := page.total()
	start := min(m.modalOffset, max(0, total-page.visible))
	end := min(start+page.visible, total)
	var lines []string
	for _, line := range page.version {
		lines = append(lines, theme.MutedStyle.Render(line))
	}
	heading := "Keys  " + m.screenName()
	if !page.scrollHeader && page.visible < total {
		heading = fmt.Sprintf("Keys  %d-%d/%d", start+1, end, total)
	}
	lines = append(lines, components.ModalTitleStyle(components.ModalInfo).Render(heading))
	items := page.items
	if !page.scrollHeader {
		items = items[start:end]
	}
	for _, item := range items {
		h := item.Help()
		label := lipgloss.PlaceHorizontal(10, lipgloss.Left, theme.KeyStyle.Render(h.Key))
		lines = append(lines, label+theme.ShortcutStyle.Render(h.Desc))
	}
	if page.scrollHeader {
		lines = lines[start:end]
	}
	lines = append(lines, theme.MutedStyle.Render("Esc  Close"))
	return components.RenderModal(width, strings.Join(lines, "\n"), page.width)
}

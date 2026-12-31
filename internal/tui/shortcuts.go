package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tui/tunnels"
)

func (m *Model) commands(frame tunnels.Frame) []key.Binding {
	switch m.screen {
	case components.ScreenMain:
		return frame.Shortcuts()
	case components.ScreenSFTP:
		return m.files.shortcuts()
	default:
		return m.create.Shortcuts(m.screen)
	}
}

// Keep exit and help on screen. Bubbles fits complete bindings into the rest.
func (m *Model) renderShortcuts(frame tunnels.Frame) string {
	width := components.RenderWidth(m.width)
	items := m.commands(frame)
	if len(items) == 0 {
		return ""
	}
	bar := m.help
	if width >= 90 {
		for i := range items {
			h := items[i].Help()
			items[i].SetHelp(" "+h.Key+" ", h.Desc)
		}
	}
	right := bar.ShortHelpView(items[len(items)-1:])
	if !m.editing() {
		label := "?"
		if width >= 90 {
			label = " ? "
		}
		hint := bar.Styles.ShortKey.Render(label)
		if width >= 52 {
			hint += theme.ShortcutStyle.Render(" Help")
		}
		right = hint + "  " + right
	}
	budget := width - 2 - lipgloss.Width(right)
	bar.SetWidth(max(1, budget-1))
	left := bar.ShortHelpView(items[:len(items)-1])
	return components.Surface(" "+components.FitLine(left, budget)+right, width, theme.ColorSurface)
}

func (b *fileBrowser) shortcuts() []key.Binding {
	switch {
	case b.Drawer.Kind == browser.Rename:
		return []key.Binding{fileKeys.Confirm, components.Binding("Ctrl+U", "Clear", "ctrl+u"), fileKeys.Cancel}
	case b.Drawer.Kind == browser.Preview:
		return []key.Binding{components.Binding("↑↓", "Scroll", "up", "down"), fileKeys.ClosePreview}
	case b.operation.active:
		return []key.Binding{fileKeys.Close}
	case b.transfer.active:
		return []key.Binding{fileKeys.Switch, fileKeys.Navigate, components.Binding("●", "Transferring"), fileKeys.Close}
	default:
		return b.entryShortcuts()
	}
}

func (b *fileBrowser) entryShortcuts() []key.Binding {
	items := make([]key.Binding, 0, 6)
	entry, ok := b.ActivePanel().Selected()
	verb := "Upload"
	if b.Focus == browser.Remote {
		verb = "Download"
	}
	switch {
	case !ok:
		parent := fileKeys.Open
		parent.SetHelp(parent.Help().Key, "Parent")
		items = append(items, parent)
	case entry.IsDir:
		sync := fileKeys.SyncDir
		sync.SetHelp(sync.Help().Key, verb+" Dir")
		items = append(items, fileKeys.Open, sync)
	case entry.Mode.IsRegular():
		sync := fileKeys.Sync
		sync.SetHelp(sync.Help().Key, verb)
		items = append(items, sync, fileKeys.Preview)
	}
	if ok {
		items = append(items, fileKeys.Rename)
	}
	return append(items, fileKeys.Switch, fileKeys.Navigate, fileKeys.Close)
}

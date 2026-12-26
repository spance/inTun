package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tunnel"
)

func (m *Model) commands(frame tunnelFrame) []key.Binding {
	switch m.screen {
	case ScreenMain:
		return frame.shortcuts()
	case ScreenSFTP:
		return m.files.shortcuts()
	default:
		return m.create.shortcuts(m.screen)
	}
}

// Keep exit and help on screen. Bubbles fits complete bindings into the rest.
func (m *Model) renderShortcuts(frame tunnelFrame) string {
	width := renderWidth(m.width)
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
		hint := bar.Styles.ShortKey.Render("?")
		if width >= 52 {
			hint += shortcutStyle.Render(" Help")
		}
		right = hint + "  " + right
	}
	budget := width - 2 - lipgloss.Width(right)
	bar.SetWidth(max(1, budget-1))
	left := bar.ShortHelpView(items[:len(items)-1])
	return commandBarStyle.Width(width).Render(fitLine(left, budget) + right)
}

func (w *tunnelWizard) shortcuts(screen Screen) []key.Binding {
	back := binding("Esc", "Back", "esc")
	navigate := navigateKeys
	choose := binding("Enter", "Select", "enter")
	switch screen {
	case ScreenSelectHost:
		if w.picker.filtering {
			return []key.Binding{choose, navigate, binding("Esc", "Clear", "esc")}
		}
		return []key.Binding{choose, navigate, binding("/", "Filter"), binding("m", "Manual"), back}
	case ScreenInputHost:
		return []key.Binding{binding("Enter", "Continue", "enter"), back}
	case ScreenSelectType:
		return []key.Binding{choose, navigate, back}
	case ScreenInputPort:
		return []key.Binding{binding("Enter", "Confirm", "enter"), binding("Ctrl+U", "Clear", "ctrl+u"), back}
	default:
		return nil
	}
}

func (b *fileBrowser) shortcuts() []key.Binding {
	switch {
	case b.drawer.kind == renameDrawer:
		return []key.Binding{fileKeys.Confirm, binding("Ctrl+U", "Clear", "ctrl+u"), fileKeys.Cancel}
	case b.drawer.kind == previewDrawer:
		return []key.Binding{binding("↑↓", "Scroll", "up", "down"), fileKeys.ClosePreview}
	case b.operation.active:
		return []key.Binding{fileKeys.Close}
	case b.transfer.active:
		return []key.Binding{fileKeys.Switch, fileKeys.Navigate, binding("●", "Transferring"), fileKeys.Close}
	default:
		return []key.Binding{fileKeys.Open, fileKeys.Switch, fileKeys.Navigate, fileKeys.Sync, fileKeys.SyncDir, fileKeys.Rename, fileKeys.Preview, fileKeys.Close}
	}
}

func (f tunnelFrame) shortcuts() []key.Binding {
	items := []key.Binding{binding("c", "Create")}
	if current, ok := f.current(); ok {
		items = append(items, navigateKeys)
		switch current.Status {
		case tunnel.StatusRunning:
			items = append(items, binding("f", "SFTP"), binding("s", "Stop"), binding("r", "Reconnect"))
		case tunnel.StatusStopped:
			items = append(items, binding("s", "Start"))
		case tunnel.StatusError:
			items = append(items, binding("r", "Reconnect"))
		case tunnel.StatusConnecting:
			items = append(items, binding("●", "Connecting"), binding("s", "Stop"))
		}
		layout := "Compact"
		if f.compact {
			layout = "Details"
		}
		items = append(items, binding("Tab", layout, "tab"), binding("d", "Delete"))
	}
	return append(items, binding("q", "Quit", "e", "q", "ctrl+c"))
}

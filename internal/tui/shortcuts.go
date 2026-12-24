package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tunnel"
)

func (m *Model) renderShortcuts(frame tunnelFrame) string {
	width := renderWidth(m.width)
	var items []key.Binding
	switch m.screen {
	case ScreenMain:
		items = frame.shortcuts()
	case ScreenSFTP:
		items = m.files.shortcuts()
	default:
		items = m.create.shortcuts(m.screen)
	}
	helpModel := m.help
	helpModel.SetWidth(max(1, width-2))
	body := truncateANSI(helpModel.ShortHelpView(items), width-2)
	return commandBarStyle.Width(width).Render(lipgloss.PlaceHorizontal(width-2, lipgloss.Center, body))
}

func (w *tunnelWizard) shortcuts(screen Screen) []key.Binding {
	back := binding("Esc", "Back", "esc")
	navigate := binding("↑↓", "Navigate", "up", "down")
	choose := binding("Enter", "Select", "enter")
	switch screen {
	case ScreenSelectHost:
		if w.picker.filtering {
			return []key.Binding{navigate, choose, binding("Esc", "Clear", "esc")}
		}
		return []key.Binding{navigate, choose, binding("/", "Filter"), binding("m", "Manual"), back}
	case ScreenInputHost:
		return []key.Binding{binding("Enter", "Continue", "enter"), back}
	case ScreenSelectType:
		return []key.Binding{navigate, choose, back}
	case ScreenInputPort:
		return []key.Binding{binding("Enter", "Confirm", "enter"), binding("Ctrl+U", "Clear", "ctrl+u"), back}
	default:
		return nil
	}
}

func (b *fileBrowser) shortcuts() []key.Binding {
	switch {
	case b.drawer.kind == renameDrawer:
		return []key.Binding{fileKeys.Confirm, fileKeys.Cancel}
	case b.drawer.kind == previewDrawer:
		return []key.Binding{fileKeys.ClosePreview}
	case b.operation.active:
		return []key.Binding{fileKeys.Close}
	case b.transfer.active:
		return []key.Binding{fileKeys.Switch, fileKeys.Navigate, binding("●", "Transferring"), fileKeys.Close}
	default:
		return []key.Binding{fileKeys.Open, fileKeys.Switch, fileKeys.Navigate, fileKeys.Sync, fileKeys.SyncDir, fileKeys.Rename, fileKeys.Preview, fileKeys.Close}
	}
}

func (f tunnelFrame) shortcuts() []key.Binding {
	items := []key.Binding{binding("↑↓", "Navigate", "up", "down", "k", "j")}
	if current, ok := f.current(); ok {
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
		items = append(items, binding("d", "Delete"))
	}
	return append(items, binding("c", "Create"), binding("q", "Quit", "e", "q", "ctrl+c"))
}

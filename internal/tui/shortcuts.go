package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tunnel"
)

type shortcutCommand struct {
	key   string
	label string
}

func (m Model) renderShortcuts(frame tunnelFrame) string {
	width := renderWidth(m.width)

	var items []shortcutCommand
	switch m.screen {
	case ScreenMain:
		items = frame.mainShortcutCommands()
	case ScreenSelectHost:
		items = []shortcutCommand{
			{"↑↓", "Navigate"},
			{"Enter", "Select"},
			{"/", "Filter"},
			{"m", "Manual"},
			{"Esc", "Back"},
		}
	case ScreenInputHost:
		items = []shortcutCommand{
			{"Enter", "Continue"},
			{"Esc", "Back"},
		}
	case ScreenSelectType:
		items = []shortcutCommand{
			{"↑↓", "Navigate"},
			{"Enter", "Select"},
			{"Esc", "Back"},
		}
	case ScreenInputPort:
		items = []shortcutCommand{
			{"Enter", "Confirm"},
			{"Ctrl+U", "Clear"},
			{"Esc", "Back"},
		}
	case ScreenSFTP:
		if m.files.drawer.kind == renameDrawer {
			items = []shortcutCommand{{"Enter", "Confirm"}, {"Esc", "Cancel"}}
		} else if m.files.drawer.kind == previewDrawer {
			items = []shortcutCommand{
				{"Esc", "Close Preview"},
			}
		} else if m.files.transfer.active {
			items = []shortcutCommand{
				{"Tab", "Switch"},
				{"↑↓", "Navigate"},
				{"●", "Transferring"},
				{"q", "Close"},
			}
		} else {
			items = []shortcutCommand{
				{"Enter", "Open"},
				{"Tab", "Switch"},
				{"↑↓", "Navigate"},
				{"s", "Sync"},
				{"r", "Sync Dir"},
				{"n", "Rename"},
				{"v", "Preview"},
				{"q", "Close"},
			}
		}
	}

	bindings := make([]key.Binding, 0, len(items))
	for _, item := range items {
		bindings = append(bindings, key.NewBinding(
			key.WithKeys(item.key),
			key.WithHelp(item.key, item.label),
		))
	}
	helpModel := m.help
	helpModel.SetWidth(max(1, width-2))
	body := helpModel.ShortHelpView(bindings)
	body = truncateANSI(body, width-2)
	return commandBarStyle.Width(width).Render(lipgloss.PlaceHorizontal(width-2, lipgloss.Center, body))
}

func (f tunnelFrame) mainShortcutCommands() []shortcutCommand {
	items := []shortcutCommand{{"↑↓", "Navigate"}}
	current, ok := f.current()
	if !ok {
		return append(items,
			shortcutCommand{"c", "Create"},
			shortcutCommand{"q", "Quit"},
		)
	}

	switch current.Status {
	case tunnel.StatusRunning:
		items = append(items,
			shortcutCommand{"f", "SFTP"},
			shortcutCommand{"s", "Stop"},
			shortcutCommand{"r", "Reconnect"},
			shortcutCommand{"d", "Delete"},
		)
	case tunnel.StatusStopped:
		items = append(items,
			shortcutCommand{"s", "Start"},
			shortcutCommand{"d", "Delete"},
		)
	case tunnel.StatusError:
		items = append(items,
			shortcutCommand{"r", "Reconnect"},
			shortcutCommand{"d", "Delete"},
		)
	case tunnel.StatusConnecting:
		items = append(items,
			shortcutCommand{"●", "Connecting"},
			shortcutCommand{"s", "Stop"},
			shortcutCommand{"d", "Delete"},
		)
	default:
		items = append(items, shortcutCommand{"d", "Delete"})
	}
	return append(items,
		shortcutCommand{"c", "Create"},
		shortcutCommand{"q", "Quit"},
	)
}

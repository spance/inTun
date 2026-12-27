package tui

import tea "charm.land/bubbletea/v2"

func (m *Model) handleQuitConfirmKeys(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter", "y", "q", "e", "ctrl+c":
		return tea.Quit
	case "esc", "n":
		m.confirmQuit = false
		return nil
	}
	return nil
}

func (m *Model) handleStatusConfirmKeys(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter", "esc", "o", "q":
		m.notice = Notice{}
		m.statusTicks = 0
	}
	return nil
}

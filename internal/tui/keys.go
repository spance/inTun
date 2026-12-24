package tui

import tea "charm.land/bubbletea/v2"

func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" && !m.confirmQuit {
		return m.requestQuit()
	}
	if m.auth.current != nil {
		cmd := m.auth.key(m.cancelCtx, msg)
		return m, cmd
	}
	if m.confirmQuit {
		return m.handleQuitConfirmKeys(msg)
	}
	if m.statusConfirm && m.statusMsg != "" {
		return m.handleStatusConfirmKeys(msg)
	}

	switch m.screen {
	case ScreenMain:
		return m.handleMainKeys(msg)
	case ScreenSelectHost, ScreenInputHost, ScreenSelectType, ScreenInputPort:
		result := m.create.key(m.screen, msg, m.height)
		cmd := m.applyWizard(result)
		return m, cmd
	case ScreenSFTP:
		exit, cmd := m.filePage().key(msg)
		if exit {
			m.screen = ScreenMain
		}
		return m, cmd
	}
	return m, nil
}

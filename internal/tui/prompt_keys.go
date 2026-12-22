package tui

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/platform"
)

func (m Model) handleQuitConfirmKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "y", "q", "e", "ctrl+c":
		return m, tea.Quit
	case "esc", "n":
		m.confirmQuit = false
		return m, nil
	}
	return m, nil
}

func (m Model) handleStatusConfirmKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc", "o", "q":
		m.statusMsg = ""
		m.statusTicks = 0
		m.statusConfirm = false
	}
	return m, nil
}

func (m Model) handlePromptKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	current := m.authQueue.Current()
	if current == nil {
		m.promptMode = false
		m.promptInput = ""
		return m, nil
	}

	var response AuthResponse
	if current.Type == platform.AuthRequestHostKey {
		switch msg.String() {
		case "enter", "a":
			response.Accept = true
		case "r", "esc":
		default:
			return m, nil
		}
	} else {
		switch msg.String() {
		case "enter":
			response = AuthResponse{Accept: true, Password: m.promptInput}
		case "esc":
		case "backspace":
			_, size := utf8.DecodeLastRuneInString(m.promptInput)
			m.promptInput = m.promptInput[:len(m.promptInput)-size]
			return m, nil
		default:
			key := msg.Key()
			if key.Code == tea.KeySpace {
				m.promptInput += " "
			} else {
				m.promptInput += key.Text
			}
			return m, nil
		}
	}
	m.authQueue.Complete(response)
	m.promptMode = false
	m.promptInput = ""
	return m, m.pollAuthRequests()
}

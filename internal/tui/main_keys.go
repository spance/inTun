package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/tunnels"
)

func (m *Model) handleMainKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, tunnels.QuitKey):
		return m.requestQuit()
	case key.Matches(msg, tunnels.CreateKey):
		m.filePage().cancelOpen()
		return m.applyWizard(m.create.Begin())
	case msg.String() == "esc":
		m.filePage().cancelOpen()
		return nil
	}
	if key.Matches(msg, components.NavigateKeys) {
		m.filePage().cancelOpen()
		rows := components.RenderHeight(m.height) - 2
		if m.err != nil {
			rows--
		}
		m.list.Move(msg.String(), components.RenderWidth(m.width), rows)
		return nil
	}
	result := m.list.Key(msg)
	if result.Open != nil {
		return m.filePage().open(*result.Open, m.manager.GetSFTPClient)
	}
	if result.Handled {
		m.filePage().cancelOpen()
	}
	if result.Notice != "" {
		m.setStatusMsg(result.Notice)
	}
	return nil
}

func (m *Model) requestQuit() tea.Cmd {
	if m.screen == components.ScreenMain {
		m.filePage().cancelOpen()
	}
	if m.list.Frame().LiveCount() == 0 {
		return tea.Quit
	}
	m.confirmQuit = true
	return nil
}

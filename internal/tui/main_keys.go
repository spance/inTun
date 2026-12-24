package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func (m Model) handleMainKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.files.operation.active {
		switch key {
		case "esc", "c", "s", "d", "r", "y", "up", "down", "j", "k":
			m.filePage().cancelOpen()
		}
	}
	switch key {
	case "c":
		cmd := m.applyWizard(m.create.begin())
		return m, cmd
	case "up", "k":
		m.selectedIndex = max(0, m.selectedIndex-1)
	case "down", "j":
		if m.selectedIndex < len(m.tunnelFrame().items)-1 {
			m.selectedIndex++
		}
	case "e", "q", "ctrl+c":
		return m.requestQuit()
	case "y", "r", "s", "d", "f":
		current, ok := m.tunnelFrame().current()
		if !ok {
			if key != "y" {
				m.setStatusMsg("No tunnel selected")
			}
			return m, nil
		}
		return m.applyTunnelAction(key, current)
	}
	return m, nil
}

func (m Model) applyTunnelAction(key string, current tunnel.Snapshot) (tea.Model, tea.Cmd) {
	var err error
	switch key {
	case "y":
		if current.Status == tunnel.StatusError && current.Failure != nil && current.Failure.Code == session.FailureHostKeyNotCached {
			err = m.manager.Restart(current.ID)
		}
	case "r":
		err = m.manager.Restart(current.ID)
	case "s":
		switch current.Status {
		case tunnel.StatusConnecting, tunnel.StatusRunning:
			err = m.manager.Stop(current.ID)
		case tunnel.StatusStopped:
			err = m.manager.Restart(current.ID)
		case tunnel.StatusError:
			m.setStatusMsg("Use [r] to reconnect")
		}
	case "d":
		err = m.manager.Delete(current.ID)
		if err == nil {
			m.selectedIndex = max(0, m.selectedIndex-1)
		}
	case "f":
		if current.Status == tunnel.StatusRunning {
			cmd := m.filePage().open(current, m.manager.GetSFTPClient)
			return m, cmd
		}
		m.setStatusMsg("Tunnel must be running to use SFTP")
	}
	if err != nil {
		m.setStatusMsg(err.Error())
	}
	return m, nil
}

func (m Model) requestQuit() (tea.Model, tea.Cmd) {
	if m.tunnelFrame().liveCount() == 0 {
		return m, tea.Quit
	}
	m.confirmQuit = true
	return m, nil
}

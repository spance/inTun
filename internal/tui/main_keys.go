package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func (m Model) handleMainKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "e", "q", "ctrl+c":
		return m.requestQuit()
	case "c":
		m.filePage().cancelOpen()
		cmd := m.applyWizard(m.create.begin())
		return m, cmd
	case "esc":
		m.filePage().cancelOpen()
		return m, nil
	}
	result := m.list.key(key)
	if result.open != nil {
		cmd := m.filePage().open(*result.open, m.manager.GetSFTPClient)
		return m, cmd
	}
	if result.handled {
		m.filePage().cancelOpen()
	}
	if result.notice != "" {
		m.setStatusMsg(result.notice)
	}
	return m, nil
}

func (m Model) requestQuit() (tea.Model, tea.Cmd) {
	if m.screen == ScreenMain {
		m.filePage().cancelOpen()
	}
	if m.list.frame().liveCount() == 0 {
		return m, tea.Quit
	}
	m.confirmQuit = true
	return m, nil
}

type listResult struct {
	handled bool
	open    *tunnel.Snapshot
	notice  string
}

func (l *tunnelList) key(key string) listResult {
	result := listResult{handled: true}
	switch key {
	case "up", "k":
		l.selected = max(0, l.selected-1)
		return result
	case "down", "j":
		l.selected = min(l.selected+1, max(0, len(l.controls.List())-1))
		return result
	case "y", "r", "s", "d", "f":
	default:
		return listResult{}
	}

	current, ok := l.frame().current()
	if !ok {
		if key != "y" {
			result.notice = "No tunnel selected"
		}
		return result
	}
	var err error
	switch key {
	case "y":
		if current.Status == tunnel.StatusError && current.Failure != nil && current.Failure.Code == session.FailureHostKeyNotCached {
			err = l.controls.Restart(current.ID)
		}
	case "r":
		err = l.controls.Restart(current.ID)
	case "s":
		switch current.Status {
		case tunnel.StatusConnecting, tunnel.StatusRunning:
			err = l.controls.Stop(current.ID)
		case tunnel.StatusStopped:
			err = l.controls.Restart(current.ID)
		case tunnel.StatusError:
			result.notice = "Use [r] to reconnect"
		}
	case "d":
		if err = l.controls.Delete(current.ID); err == nil {
			l.selected = max(0, l.selected-1)
			delete(l.history, current.ID)
		}
	case "f":
		if current.Status == tunnel.StatusRunning {
			result.open = &current
		} else {
			result.notice = "Tunnel must be running to use SFTP"
		}
	}
	if err != nil {
		result.notice = err.Error()
	}
	return result
}

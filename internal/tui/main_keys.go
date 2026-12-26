package tui

import (
	keys "charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func (m *Model) handleMainKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	switch key {
	case "e", "q", "ctrl+c":
		return m.requestQuit()
	case "c":
		m.filePage().cancelOpen()
		return m.applyWizard(m.create.begin())
	case "tab":
		if len(m.list.controls.List()) != 0 {
			m.list.compact = !m.list.compact
		}
		return nil
	case "esc":
		m.filePage().cancelOpen()
		return nil
	}
	if keys.Matches(msg, navigateKeys) {
		m.filePage().cancelOpen()
		rows := renderHeight(m.height) - 2
		if m.err != nil {
			rows--
		}
		m.list.move(key, renderWidth(m.width), rows)
		return nil
	}
	result := m.list.key(key)
	if result.open != nil {
		return m.filePage().open(*result.open, m.manager.GetSFTPClient)
	}
	if result.handled {
		m.filePage().cancelOpen()
	}
	if result.notice != "" {
		m.setStatusMsg(result.notice)
	}
	return nil
}

func (l *tunnelList) move(key string, width, height int) {
	rows := max(1, height/(minTunnelRows+1))
	if l.compact {
		rows = newTunnelGrid(width).pageSize(height)
	}
	cursor := selection{index: l.selected, offset: l.offset}
	cursor.navigate(key, len(l.controls.List()), rows)
	l.selected, l.offset = cursor.index, cursor.offset
}

func (m *Model) requestQuit() tea.Cmd {
	if m.screen == ScreenMain {
		m.filePage().cancelOpen()
	}
	if m.list.frame().liveCount() == 0 {
		return tea.Quit
	}
	m.confirmQuit = true
	return nil
}

type listResult struct {
	handled bool
	open    *tunnel.Snapshot
	notice  string
}

func (l *tunnelList) key(key string) listResult {
	result := listResult{handled: true}
	switch key {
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

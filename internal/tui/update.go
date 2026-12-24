package tui

import (
	"os"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"
)

func checkTerminalSize() tea.Msg {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return nil
	}
	return sizeMsg{width: w, height: h}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m = m.resizeComponents(msg.Width, msg.Height)
		if m.screen == ScreenSFTP {
			m = m.normalizeSFTPScroll()
		}
		return m, nil
	case sizeMsg:
		if msg.width != m.width || msg.height != m.height {
			m.width = msg.width
			m.height = msg.height
			m = m.resizeComponents(msg.width, msg.height)
			if m.screen == ScreenSFTP {
				m = m.normalizeSFTPScroll()
			}
		}
		return m, nil
	case tea.KeyMsg:
		return m.handleKeyPress(msg)
	case tea.PasteMsg:
		if m.auth.current != nil {
			m.auth.paste(msg.Content)
		} else if !m.confirmQuit && !m.statusConfirm {
			cmd := m.create.paste(m.screen, msg)
			if m.screen == ScreenInputHost || m.screen == ScreenInputPort {
				m.err = nil
			}
			return m, cmd
		}
		return m, nil
	case spinner.TickMsg:
		if !m.spinnerVisible() {
			m.spinnerActive = false
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tickMsg:
		m.sampleTunnelTraffic()
		if !m.statusConfirm && m.statusTicks > 0 {
			m.statusTicks--
			if m.statusTicks == 0 {
				m.statusMsg = ""
			}
		}
		if m.sftpTransferring && m.sftpProgress != nil {
			snapshot := m.sftpProgress.Snapshot()
			m.sftpProgress.SetSpeed((snapshot.Done - m.sftpPrevDone) * 2)
			m.sftpPrevDone = snapshot.Done
		}
		spin := m.startSpinner()
		return m, tea.Batch(
			spin,
			tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
				return tickMsg{}
			}),
			checkTerminalSize,
		)
	case authRequestMsg:
		cmd := m.auth.show(m.cancelCtx, msg.request)
		return m, cmd
	case authExpiredMsg:
		cmd := m.auth.dismiss(m.cancelCtx, msg.response)
		return m, cmd
	case sftpOpenResultMsg:
		return m.handleSFTPOpenResult(msg)
	case sftpNavigateResultMsg:
		return m.handleSFTPNavigateResult(msg), nil
	case sftpPreviewResultMsg:
		return m.handleSFTPPreviewResult(msg), nil
	case sftpRenameResultMsg:
		return m.handleSFTPRenameResult(msg)
	case sftpRefreshResultMsg:
		return m.handleSFTPRefreshResult(msg), nil
	case sftpPlanResultMsg:
		return m.handleSFTPPlanResult(msg)
	case sftpTransferResult:
		return m.handleSFTPTransferResult(msg)
	}

	return m, nil
}

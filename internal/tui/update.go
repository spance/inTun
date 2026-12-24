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
		m.resize(msg.Width, msg.Height)
	case sizeMsg:
		if m.width != msg.width || m.height != msg.height {
			m.resize(msg.width, msg.height)
		}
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
		cmd := m.filePage().spin(msg, m.filePageVisible())
		return m, cmd
	case tickMsg:
		m.sampleTunnelTraffic()
		if !m.statusConfirm && m.statusTicks > 0 {
			m.statusTicks--
			if m.statusTicks == 0 {
				m.statusMsg = ""
			}
		}
		spin := m.filePage().tick(m.filePageVisible())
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
		if m.screen != ScreenMain {
			if msg.Client != m.files.client {
				return m, closeFileClient(msg.Client)
			}
			return m, nil
		}
		opened, cmd := m.filePage().opened(msg)
		if opened {
			m.screen = ScreenSFTP
		}
		return m, cmd
	default:
		if m.screen == ScreenSFTP {
			cmd := m.filePage().update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m *Model) resize(width, height int) {
	m.width, m.height = width, height
	m.resizeComponents(width, height)
	if m.screen == ScreenSFTP {
		m.filePage().fitPanels()
	}
}

func (m *Model) filePageVisible() bool {
	return m.screen == ScreenSFTP && m.auth.current == nil && !m.confirmQuit && m.statusMsg == ""
}

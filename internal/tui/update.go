package tui

import (
	"os"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/prompt"
	"golang.org/x/term"
)

func checkTerminalSize() tea.Msg {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return nil
	}
	return sizeMsg{width: w, height: h}
}

// Update consumes one terminal event or command result and returns the new state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	layer := m.inputLayer()
	cmd := m.dispatch(msg)
	if layer != m.inputLayer() {
		m.modalOffset = 0
	}
	return m, cmd
}

func (m *Model) dispatch(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
	case sizeMsg:
		if m.width != msg.width || m.height != msg.height {
			m.resize(msg.width, msg.height)
		}
	case tea.KeyPressMsg:
		if m.tooSmall() {
			return m.handleResizeKeys(msg)
		}
		return m.handleKeyPress(msg)
	case tea.PasteMsg:
		if m.tooSmall() {
			return nil
		}
		return m.paste(msg)
	case spinner.TickMsg:
		return m.filePage().spin(msg, m.filePageVisible())
	case tickMsg:
		// The monitor publishes once per second; UI ticks also drive
		// half-second notifications and the transfer rate display.
		if m.lastTrafficSample.IsZero() || msg.at.Sub(m.lastTrafficSample) >= time.Second {
			m.list.Sample()
			m.lastTrafficSample = msg.at
		}
		if !m.notice.RequireAck && m.statusTicks > 0 {
			m.statusTicks--
			if m.statusTicks == 0 {
				m.notice.Message = ""
			}
		}
		spin := m.filePage().tick(m.filePageVisible())
		return tea.Batch(spin, nextTick(), checkTerminalSize)
	case prompt.RequestMsg:
		return m.auth.Show(m.cancelCtx, msg.Request)
	case prompt.ExpiredMsg:
		return m.auth.Dismiss(m.cancelCtx, msg.Response)
	case sftpOpenResultMsg:
		if m.screen != components.ScreenMain {
			if msg.Client != m.files.client {
				return closeFileClient(msg.Client)
			}
			return nil
		}
		opened, cmd := m.filePage().opened(msg)
		if opened {
			m.screen = components.ScreenSFTP
			m.showHelp = false
		}
		return cmd
	default:
		if m.screen == components.ScreenSFTP {
			return m.filePage().update(msg)
		}
	}
	return nil
}

func (m *Model) resize(width, height int) {
	m.width, m.height = width, height
	m.create.Resize(width, height)
	if m.screen == components.ScreenSFTP {
		m.filePage().frame().Fit()
	}
}

func (m *Model) filePageVisible() bool {
	return m.screen == components.ScreenSFTP && !m.tooSmall() && m.inputLayer() == pageLayer
}

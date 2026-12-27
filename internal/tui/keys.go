package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
)

type inputLayer uint8

const (
	pageLayer inputLayer = iota
	helpLayer
	approvalLayer
	noticeLayer
	authLayer
	quitLayer
)

// Drawing, key presses and paste must agree on which layer owns input.
func (m *Model) inputLayer() inputLayer {
	switch {
	case m.confirmQuit:
		return quitLayer
	case m.auth.Active():
		return authLayer
	case m.notice.RequireAck && m.notice.Message != "":
		return noticeLayer
	case m.screen == components.ScreenSFTP && m.files.pending != nil,
		m.screen == components.ScreenInputPort && m.create.Confirming():
		return approvalLayer
	case m.showHelp:
		return helpLayer
	default:
		return pageLayer
	}
}

func (m *Model) editing() bool {
	switch m.screen {
	case components.ScreenSelectHost:
		return m.create.Filtering()
	case components.ScreenInputHost, components.ScreenInputPort:
		return true
	case components.ScreenSFTP:
		return m.files.Drawer.Kind == browser.Rename
	}
	return false
}

func (m *Model) paste(msg tea.PasteMsg) tea.Cmd {
	switch m.inputLayer() {
	case authLayer:
		m.auth.Paste(msg.Content)
	case pageLayer:
		if m.screen == components.ScreenSFTP {
			if m.files.Drawer.Kind == browser.Rename && !strings.ContainsAny(msg.Content, "\x00\r\n") {
				m.files.Drawer.Text += msg.Content
			}
			return nil
		}
		if m.editing() {
			m.err = nil
			return m.create.Paste(m.screen, msg)
		}
	}
	return nil
}

// An obscured dialog cannot accept a blind Enter, even during shutdown.
func (m *Model) handleResizeKeys(msg tea.KeyPressMsg) tea.Cmd {
	if msg.Key().IsRepeat {
		return nil
	}
	if !m.confirmQuit && msg.String() == "ctrl+c" {
		return m.requestQuit()
	}
	if m.confirmQuit && components.RenderWidth(m.width) >= len("Exit? y/n") {
		switch msg.String() {
		case "y", "n", "esc":
			return m.handleQuitConfirmKeys(msg)
		}
	}
	return nil
}

func (m *Model) handleKeyPress(msg tea.KeyPressMsg) tea.Cmd {
	name := msg.String()
	layer := m.inputLayer()
	typing := layer == pageLayer && m.editing() || layer == authLayer && m.auth.AcceptsText()
	if msg.Key().IsRepeat && (name == "enter" || name == "esc" || name == "ctrl+c" || !typing && !key.Matches(msg, components.NavigateKeys)) {
		return nil
	}
	if name == "ctrl+c" && layer != quitLayer {
		return m.requestQuit()
	}
	if layer != pageLayer && layer != helpLayer && msg.Key().Text == "" && key.Matches(msg, components.NavigateKeys) {
		dialog := m.activeModal(components.RenderWidth(m.width))
		m.modalOffset = scrollOffset(name, m.modalOffset, dialog.RowCount(), dialog.VisibleRows(components.RenderHeight(m.height)))
		return nil
	}
	switch layer {
	case quitLayer:
		return m.handleQuitConfirmKeys(msg)
	case authLayer:
		return m.auth.Key(m.cancelCtx, msg)
	case noticeLayer:
		return m.handleStatusConfirmKeys(msg)
	case helpLayer:
		m.handleHelpKey(name)
		return nil
	case pageLayer:
		if name == "?" && !m.editing() {
			m.showHelp = true
			return nil
		}
	}

	switch m.screen {
	case components.ScreenMain:
		return m.handleMainKeys(msg)
	case components.ScreenSelectHost, components.ScreenInputHost, components.ScreenSelectType, components.ScreenInputPort:
		result := m.create.Key(m.screen, msg, m.height)
		return m.applyWizard(result)
	case components.ScreenSFTP:
		exit, cmd := m.filePage().key(msg)
		if exit {
			m.screen = components.ScreenMain
		}
		return cmd
	}
	return nil
}

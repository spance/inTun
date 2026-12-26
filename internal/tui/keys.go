package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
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
	case m.auth.current != nil:
		return authLayer
	case m.statusConfirm && m.statusMsg != "":
		return noticeLayer
	case m.screen == ScreenSFTP && m.files.pending != nil,
		m.screen == ScreenInputPort && m.create.form.pending != nil:
		return approvalLayer
	case m.showHelp:
		return helpLayer
	default:
		return pageLayer
	}
}

func (m *Model) editing() bool {
	switch m.screen {
	case ScreenSelectHost:
		return m.create.picker.filtering
	case ScreenInputHost, ScreenInputPort:
		return true
	case ScreenSFTP:
		return m.files.drawer.kind == renameDrawer
	}
	return false
}

func (m *Model) paste(msg tea.PasteMsg) tea.Cmd {
	switch m.inputLayer() {
	case authLayer:
		m.auth.paste(msg.Content)
	case pageLayer:
		if m.screen == ScreenSFTP {
			if m.files.drawer.kind == renameDrawer && !strings.ContainsAny(msg.Content, "\x00\r\n") {
				m.files.drawer.text += msg.Content
			}
			return nil
		}
		if m.editing() {
			m.err = nil
			return m.create.paste(m.screen, msg)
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
	if m.confirmQuit && renderWidth(m.width) >= len("Exit? y/n") {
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
	typing := layer == pageLayer && m.editing() || layer == authLayer && m.auth.acceptsText()
	if msg.Key().IsRepeat && (name == "enter" || name == "esc" || name == "ctrl+c" || !typing && !key.Matches(msg, navigateKeys)) {
		return nil
	}
	if name == "ctrl+c" && layer != quitLayer {
		return m.requestQuit()
	}
	if layer != pageLayer && layer != helpLayer && msg.Key().Text == "" && key.Matches(msg, navigateKeys) {
		dialog := m.activeModal(renderWidth(m.width))
		m.modalOffset = scrollOffset(name, m.modalOffset, len(dialog.rows), dialog.visibleRows(renderHeight(m.height)))
		return nil
	}
	switch layer {
	case quitLayer:
		return m.handleQuitConfirmKeys(msg)
	case authLayer:
		return m.auth.key(m.cancelCtx, msg)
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
	case ScreenMain:
		return m.handleMainKeys(msg)
	case ScreenSelectHost, ScreenInputHost, ScreenSelectType, ScreenInputPort:
		result := m.create.key(m.screen, msg, m.height)
		return m.applyWizard(result)
	case ScreenSFTP:
		exit, cmd := m.filePage().key(msg)
		if exit {
			m.screen = ScreenMain
		}
		return cmd
	}
	return nil
}

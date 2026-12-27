package tui

import (
	"fmt"
	"strings"

	"github.com/spance/intun/internal/tui/components"
)

func (m Model) renderQuitConfirmModal(width int) components.ModalView {
	liveCount := m.list.Frame().LiveCount()
	return components.RenderModalSpec(width, components.ModalSpec{
		Title:    "Confirm Exit",
		Severity: components.ModalWarning,
		Body: []string{
			"Active tunnels are still running",
			fmt.Sprintf("%d live tunnel(s) will be closed when inTun exits.", liveCount),
		},
		Actions: []components.ModalAction{
			{Key: "Enter/Y/Q", Label: "Exit"},
			{Key: "Esc/N", Label: "Cancel"},
		},
		Width: 56,
	})
}

func (m Model) renderStatusOverlay(width int) components.ModalView {
	if m.inputLayer() == approvalLayer && m.screen == components.ScreenSFTP {
		return m.filePage().confirmation(width)
	}
	if m.notice.Message == "" {
		return components.ModalView{}
	}
	body := strings.Split(m.notice.Message, "\n")
	var actions []components.ModalAction
	if m.notice.RequireAck {
		actions = []components.ModalAction{{Key: "Enter/Esc", Label: "OK"}}
	}
	return components.RenderModalSpec(width, components.ModalSpec{
		Title:   "Notice",
		Body:    body,
		Fields:  m.notice.Fields,
		Actions: actions,
	})
}

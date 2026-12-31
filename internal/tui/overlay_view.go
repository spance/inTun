package tui

import (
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
			components.Quantity(liveCount, "live tunnel") + " will be closed when inTun exits.",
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
	title := m.notice.Title
	if title == "" {
		title = "Notice"
	}
	body := strings.Split(m.notice.Message, "\n")
	var actions []components.ModalAction
	if m.notice.RequireAck {
		actions = []components.ModalAction{{Key: "Enter/Esc", Label: "OK"}}
	}
	return components.RenderModalSpec(width, components.ModalSpec{
		Title:    title,
		Severity: m.notice.Severity,
		Body:     body,
		Fields:   m.notice.Fields,
		Actions:  actions,
	})
}

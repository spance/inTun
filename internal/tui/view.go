package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tui/tunnels"
)

// View renders the active layer without performing filesystem or network I/O.
func (m Model) View() tea.View {
	view := tea.NewView(m.renderView())
	view.AltScreen = true
	view.KeyboardEnhancements.ReportEventTypes = true
	view.WindowTitle = "inTun"
	view.BackgroundColor = theme.ColorPanel
	return view
}

func (m *Model) tooSmall() bool {
	return components.RenderWidth(m.width) < minTermWidth || components.RenderHeight(m.height) < minTermHeight
}

// Rendering and page navigation must reserve the same header and footer rows.
func (m *Model) bodyLayout() (rows int, gap string) {
	height := components.RenderHeight(m.height)
	rows = height - 2
	if m.err != nil {
		rows--
	} else if height >= 16 && m.screen != components.ScreenSFTP {
		rows--
		gap = "\n"
	}
	return rows, gap
}

func (m Model) renderView() string {
	width := components.RenderWidth(m.width)
	height := components.RenderHeight(m.height)
	if m.tooSmall() {
		message := fmt.Sprintf("Resize to %dx%d", minTermWidth, minTermHeight)
		if m.confirmQuit {
			message = "Exit? y/n"
		}
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, theme.WarningStyle.Render(components.Truncate(message, width)))
	}

	// Modals use an opaque full-screen mask, so no underlying page is needed.
	if modal := m.activeModal(width); modal.Content != "" {
		return components.OverlayCentered("", modal.Fit(height, m.modalOffset), width, height)
	}
	var frame tunnels.Frame
	if m.screen == components.ScreenMain {
		frame = m.list.Frame()
	}
	footer := m.renderShortcuts(frame)
	title := "inTun  Interactive SSH Tunnel"
	if m.screen == components.ScreenSFTP {
		title = "inTun  " + m.files.hostLabel
	} else if width < 64 {
		title = "inTun"
	}
	header := renderTopBar(width, title, m.screenName(), m.version)

	rows, gap := m.bodyLayout()
	if m.err != nil {
		header += "\n" + theme.ErrorStyle.Render("Error: "+components.Truncate(m.err.Error(), width-7))
	}
	var body string
	switch m.screen {
	case components.ScreenMain:
		body = m.list.View(frame, width, rows)
	case components.ScreenSelectHost, components.ScreenInputHost, components.ScreenSelectType, components.ScreenInputPort:
		body = m.create.View(m.screen, width, height)
	case components.ScreenSFTP:
		body = m.filePage().frame().Render()
	}
	body = strings.TrimRight(body, "\n")
	if used := lipgloss.Height(body); used > rows {
		body = lipgloss.NewStyle().MaxHeight(rows).Render(body)
	} else {
		body += strings.Repeat("\n", rows-used)
	}
	if m.notice.Message != "" && !m.notice.RequireAck {
		// Transient feedback must never mask the page that still owns input.
		footer = theme.WarningStyle.Bold(true).Background(theme.ColorSurface).Render(" ! ") +
			theme.BarStyle.Render(components.FitLine(components.Truncate(m.notice.Message, width-4), width-3))
	}
	return header + "\n" + gap + body + "\n" + footer
}

func (m Model) activeModal(width int) components.ModalView {
	switch m.inputLayer() {
	case quitLayer:
		return m.renderQuitConfirmModal(width)
	case authLayer:
		return m.auth.View(width)
	case noticeLayer:
		return m.renderStatusOverlay(width)
	case approvalLayer:
		if m.screen == components.ScreenSFTP {
			return m.filePage().confirmation(width)
		}
		return m.create.Confirmation(width)
	case helpLayer:
		return m.helpView(width)
	}
	return components.ModalView{}
}

func (m Model) screenName() string {
	switch m.screen {
	case components.ScreenMain:
		return "TUNNELS"
	case components.ScreenSelectHost:
		return "HOSTS"
	case components.ScreenInputHost:
		return "CONNECT"
	case components.ScreenSelectType:
		return "TYPES"
	case components.ScreenInputPort:
		return "PORT"
	case components.ScreenSFTP:
		return "SFTP"
	default:
		return ""
	}
}

func renderTopBar(width int, title, mode, version string) string {
	width = max(1, width)
	versionStyle := lipgloss.NewStyle().
		Background(theme.ColorSurface).
		Foreground(theme.ColorMuted).
		Padding(0, 1)
	modeStyle := lipgloss.NewStyle().
		Background(theme.ColorAccent).
		Foreground(theme.ColorPanel).
		Bold(true).
		Padding(0, 1)

	modePill := modeStyle.Render(components.Truncate(mode, max(1, width/4)))
	versionPill := ""
	if width >= 48 && version != "" {
		versionPill = versionStyle.Render(components.Truncate(version, 16))
	}
	// Leave a short rule even when a long SFTP destination fills the title.
	room := width - lipgloss.Width(modePill) - lipgloss.Width(versionPill)
	label := components.TruncateMiddle(title, room-theme.TitleStyle.GetHorizontalFrameSize()-2)
	left := theme.TitleStyle.Render(label)
	rule := theme.LineStyle.Render(strings.Repeat("─", max(0, room-lipgloss.Width(left))))
	return components.TruncateANSI(left+versionPill+rule+modePill, width)
}

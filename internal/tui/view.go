package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const compactHeight = 12

func (m Model) View() tea.View {
	view := tea.NewView(m.renderView())
	view.AltScreen = true
	view.KeyboardEnhancements.ReportEventTypes = true
	view.WindowTitle = "inTun"
	view.BackgroundColor = colorPanel
	return view
}

func (m *Model) tooSmall() bool {
	return renderWidth(m.width) < minTermWidth || renderHeight(m.height) < minTermHeight
}

func (m Model) renderView() string {
	width := renderWidth(m.width)
	height := renderHeight(m.height)
	if m.tooSmall() {
		message := fmt.Sprintf("Resize to %dx%d", minTermWidth, minTermHeight)
		if m.confirmQuit {
			message = "Exit? y/n"
		}
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, warningStyle.Render(truncate(message, width)))
	}

	// Modals use an opaque full-screen mask, so no underlying page is needed.
	if modal := m.activeModal(width); modal.content != "" {
		return overlayCentered("", modal.fit(height, m.modalOffset), width, height)
	}
	var frame tunnelFrame
	if m.screen == ScreenMain {
		frame = m.list.frame()
	}
	footer := m.renderShortcuts(frame)
	title := "inTun  Interactive SSH Tunnel"
	if m.screen == ScreenSFTP {
		title = "inTun  " + m.files.hostLabel
	} else if width < 64 {
		title = "inTun"
	}
	header := renderTopBar(width, title, m.screenName(), m.version)

	// The page cannot take rows reserved for the header and command bar.
	rows := height - 2
	if m.err != nil {
		header += "\n" + errorStyle.Render("Error: "+truncate(m.err.Error(), width-7))
		rows--
	}
	var body string
	switch m.screen {
	case ScreenMain:
		body = m.list.view(frame, width, rows)
	case ScreenSelectHost, ScreenInputHost, ScreenSelectType, ScreenInputPort:
		body = m.create.view(m.screen, width, height)
	case ScreenSFTP:
		body = m.filePage().view()
	}
	body = strings.TrimRight(body, "\n")
	if used := lipgloss.Height(body); used > rows {
		body = lipgloss.NewStyle().MaxHeight(rows).Render(body)
	} else {
		body += strings.Repeat("\n", rows-used)
	}
	if m.statusMsg != "" && !m.statusConfirm {
		// Transient feedback must never mask the page that still owns input.
		footer = commandBarStyle.Width(width).Render(warningStyle.Bold(true).Render("! ") + truncate(m.statusMsg, width-4))
	}
	return header + "\n" + body + "\n" + footer
}

func (m Model) activeModal(width int) ModalView {
	switch m.inputLayer() {
	case quitLayer:
		return m.renderQuitConfirmModal(width)
	case authLayer:
		return m.auth.view(width)
	case noticeLayer:
		return m.renderStatusOverlay(width)
	case approvalLayer:
		if m.screen == ScreenSFTP {
			return m.filePage().confirmation(width)
		}
		return m.create.form.confirmation(width)
	case helpLayer:
		return m.helpView(width)
	}
	return ModalView{}
}

func (m Model) screenName() string {
	switch m.screen {
	case ScreenMain:
		return "TUNNELS"
	case ScreenSelectHost:
		return "HOSTS"
	case ScreenInputHost:
		return "CONNECT"
	case ScreenSelectType:
		return "TYPES"
	case ScreenInputPort:
		return "PORT"
	case ScreenSFTP:
		return "SFTP"
	default:
		return ""
	}
}

func renderTopBar(width int, title, mode, version string) string {
	width = max(1, width)
	versionStyle := lipgloss.NewStyle().
		Background(colorSurface).
		Foreground(colorMuted).
		Padding(0, 1)
	modeStyle := lipgloss.NewStyle().
		Background(colorAccent).
		Foreground(colorPanel).
		Bold(true).
		Padding(0, 1)

	modePill := modeStyle.Render(truncate(mode, max(1, width/4)))
	versionPill := ""
	if width >= 48 {
		versionPill = versionStyle.Render(truncate(version, 16))
	}
	right := ""
	if width >= 64 {
		right = mutedStyle.Render(" " + time.Now().Format("15:04"))
	}
	optionalWidth := lipgloss.Width(versionPill) + lipgloss.Width(modePill) + lipgloss.Width(right)
	titleBudget := width - optionalWidth
	if titleBudget < 8 && right != "" {
		optionalWidth -= lipgloss.Width(right)
		right = ""
		titleBudget = width - optionalWidth
	}
	if titleBudget < 8 && versionPill != "" {
		optionalWidth -= lipgloss.Width(versionPill)
		versionPill = ""
		titleBudget = width - optionalWidth
	}
	left := titleStyle.Render(truncate(title, max(1, titleBudget-2)))
	ruleWidth := width - lipgloss.Width(left) - optionalWidth
	rule := lineStyle.Render(strings.Repeat("─", max(0, ruleWidth)))
	result := lipgloss.JoinHorizontal(lipgloss.Center, left, versionPill, modePill, rule, right)
	return truncateANSI(result, width)
}

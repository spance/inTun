package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	view := tea.NewView(m.renderView())
	view.AltScreen = true
	view.WindowTitle = "inTun"
	view.BackgroundColor = colorPanel
	return view
}

func (m Model) renderView() string {
	width := renderWidth(m.width)
	height := renderHeight(m.height)
	if width < minTermWidth || height < 8 {
		title := renderTopBar(width, "inTun", m.screenName(), m.version)
		body := lipgloss.Place(
			width,
			max(1, height-2),
			lipgloss.Center,
			lipgloss.Center,
			warningStyle.Render(fmt.Sprintf("Terminal too small\nNeed at least %d x 8", minTermWidth)),
		)
		return title + "\n" + body
	}

	// Modals use an opaque full-screen mask, so no underlying page is needed.
	if modal := m.activeModal(width); modal.content != "" {
		return overlayCentered("", modal, width, height)
	}
	var frame tunnelFrame
	if m.screen == ScreenMain {
		frame = m.tunnelFrame()
	}
	shortcuts := m.renderShortcuts(frame)

	var b strings.Builder
	var title string
	if m.screen == ScreenSFTP {
		title = fmt.Sprintf("inTun  %s", m.sftpHostLabel)
	} else {
		title = "inTun  Interactive SSH Tunnel"
	}
	b.WriteString(renderTopBar(width, title, m.screenName(), m.version))
	b.WriteString("\n")

	if m.screen != ScreenSFTP {
		b.WriteString("\n")
	}

	if m.err != nil {
		b.WriteString(errorStyle.Render("Error: " + truncate(m.err.Error(), width-7)))
		b.WriteString("\n\n")
	}

	switch m.screen {
	case ScreenMain:
		available := height - strings.Count(b.String(), "\n") - lipgloss.Height(shortcuts)
		b.WriteString(m.renderMainScreen(frame, available))
	case ScreenSelectHost:
		b.WriteString(m.renderHostSelect())
	case ScreenInputHost:
		b.WriteString(m.renderManualHostInput())
	case ScreenSelectType:
		b.WriteString(m.renderTypeSelect())
	case ScreenInputPort:
		b.WriteString(m.renderPortInput())
	case ScreenSFTP:
		b.WriteString(m.renderSFTPScreen())
	}

	content := b.String()
	remainingLines := height - lipgloss.Height(content+shortcuts)
	if remainingLines > 0 {
		content += strings.Repeat("\n", remainingLines)
	}
	return content + shortcuts
}

func (m Model) activeModal(width int) ModalView {
	switch {
	case m.auth.current != nil:
		return m.auth.view(width)
	case m.confirmQuit:
		return m.renderQuitConfirmModal(width)
	case m.pendingTunnelCreate != nil:
		return m.renderTunnelCreateConfirmModal(width)
	default:
		return m.renderStatusOverlay(width)
	}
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
		right = mutedStyle.Render(time.Now().Format("15:04"))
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
	rule := lipgloss.NewStyle().
		Foreground(colorMuted).
		PaddingChar('─').
		Width(max(0, ruleWidth)).
		Render("")
	result := lipgloss.JoinHorizontal(lipgloss.Center, left, versionPill, modePill, rule, right)
	return truncateANSI(result, width)
}

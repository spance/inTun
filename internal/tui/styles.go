package tui

import "charm.land/lipgloss/v2"

var (
	colorSurface   = lipgloss.Color("#191E25")
	colorPanel     = lipgloss.Color("#0F1217")
	colorPanelHi   = lipgloss.Color("#213840")
	colorRule      = lipgloss.Color("#343E48")
	colorText      = lipgloss.Color("#D7DEE7")
	colorMuted     = lipgloss.Color("#8F9BAA")
	colorAccent    = lipgloss.Color("#61D4CE")
	colorAccent2   = lipgloss.Color("#7049C6")
	colorRemote    = lipgloss.Color("#AFA6FF")
	colorSuccess   = lipgloss.Color("#71D3A2")
	colorWarning   = lipgloss.Color("#E8B667")
	colorDanger    = lipgloss.Color("#FF827C")
	colorDangerDim = lipgloss.Color("#5A2328")
	colorSelected  = lipgloss.Color("#E6EDF3")

	titleStyle = lipgloss.NewStyle().
			Foreground(colorSelected).
			Background(colorAccent2).
			Bold(true).
			Padding(0, 1)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorDanger)

	selectedStyle = lipgloss.NewStyle().
			Foreground(colorSelected).
			Bold(true)

	shortcutStyle = lipgloss.NewStyle().
			Foreground(colorText)

	lineStyle = lipgloss.NewStyle().
			Foreground(colorRule)

	dirStyle = lipgloss.NewStyle().
			Foreground(colorAccent)

	accentStyle = lipgloss.NewStyle().
			Foreground(colorAccent)

	remoteStyle = lipgloss.NewStyle().
			Foreground(colorRemote)

	successStyle = lipgloss.NewStyle().
			Foreground(colorSuccess)

	warningStyle = lipgloss.NewStyle().
			Foreground(colorWarning)

	dangerStyle = lipgloss.NewStyle().
			Foreground(colorDanger)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	sectionTitleStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true).
				Padding(0, 1)

	eyebrowStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Bold(true)

	listItemStyle = lipgloss.NewStyle().
			Foreground(colorText).
			Padding(0, 1).
			MarginBottom(1)

	listSelectedStyle = lipgloss.NewStyle().
				Foreground(colorSelected).
				Background(colorPanelHi).
				Bold(true).
				Padding(0, 1).
				MarginBottom(1)

	commandBarStyle = lipgloss.NewStyle().
			Background(colorSurface).
			Foreground(colorText).
			Padding(0, 1)

	labelPillStyle = lipgloss.NewStyle().
			Foreground(colorPanel).
			Background(colorWarning).
			Bold(true).
			Padding(0, 1).
			MarginRight(1)
)

func uiBorder() lipgloss.Border {
	return lipgloss.RoundedBorder()
}

func panelStyle(width, height int, focused bool) lipgloss.Style {
	style := lipgloss.NewStyle().
		Width(width).
		Border(uiBorder()).
		BorderForeground(colorRule).
		Padding(0, 1)
	if height > 0 {
		style = style.Height(height)
	}
	if focused {
		style = style.BorderForeground(colorAccent)
	}
	return style
}

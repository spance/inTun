package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

var (
	ColorSurface    = lipgloss.Color("#191E25")
	ColorPanel      = lipgloss.Color("#0F1217")
	ColorPanelHi    = lipgloss.Color("#213840")
	ColorRule       = lipgloss.Color("#343E48")
	ColorIdleBorder = lipgloss.Color("#252E38")
	ColorFlowLow    = lipgloss.Color("#536575")
	ColorFlowMid    = lipgloss.Color("#718594")
	ColorText       = lipgloss.Color("#D7DEE7")
	ColorMuted      = lipgloss.Color("#8F9BAA")
	ColorAccent     = lipgloss.Color("#61D4CE")
	ColorAccent2    = lipgloss.Color("#7049C6")
	ColorRemote     = lipgloss.Color("#AFA6FF")
	ColorSuccess    = lipgloss.Color("#71D3A2")
	ColorWarning    = lipgloss.Color("#E8B667")
	ColorDanger     = lipgloss.Color("#FF827C")
	ColorDangerDim  = lipgloss.Color("#5A2328")
	ColorSelected   = lipgloss.Color("#E6EDF3")

	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorSelected).
			Background(ColorAccent2).
			Bold(true).
			Padding(0, 1)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorDanger)

	SelectedStyle = lipgloss.NewStyle().
			Foreground(ColorSelected).
			Bold(true)

	ShortcutStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	LineStyle = lipgloss.NewStyle().
			Foreground(ColorRule)

	DirStyle = lipgloss.NewStyle().
			Foreground(ColorAccent)

	AccentStyle = lipgloss.NewStyle().
			Foreground(ColorAccent)

	RemoteStyle = lipgloss.NewStyle().
			Foreground(ColorRemote)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorWarning)

	DangerStyle = lipgloss.NewStyle().
			Foreground(ColorDanger)

	MutedStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	SectionTitleStyle = lipgloss.NewStyle().
				Foreground(ColorAccent).
				Bold(true).
				Padding(0, 1)

	EyebrowStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Bold(true)

	BarStyle = lipgloss.NewStyle().
			Background(ColorSurface).
			Foreground(ColorText)

	LabelPillStyle = Badge(ColorWarning).MarginRight(1)
	KeyStyle       = AccentStyle.Background(ColorPanelHi).Bold(true)
	CursorStyle    = AccentStyle.Bold(true)
	FocusStyle     = SelectedStyle.Background(ColorPanelHi)
)

// Badge reserves the same horizontal inset for modes, statuses and dialogs.
func Badge(tone color.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorPanel).Background(tone).Bold(true).Padding(0, 1)
}

// Border returns the shared dialog and list outline.
func Border() lipgloss.Border {
	return lipgloss.RoundedBorder()
}

// Panel includes the border and padding in the requested dimensions.
func Panel(width, height int, focused bool) lipgloss.Style {
	style := lipgloss.NewStyle().
		Width(width).
		Border(Border()).
		BorderForeground(ColorRule).
		Padding(0, 1)
	if height > 0 {
		style = style.Height(height)
	}
	if focused {
		style = style.BorderForeground(ColorAccent)
	}
	return style
}

package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/theme"
)

func newHelp() help.Model {
	helpModel := help.New()
	helpModel.ShortSeparator = "  "
	helpModel.Ellipsis = ""
	helpModel.Styles.ShortKey = lipgloss.NewStyle().
		Background(theme.ColorPanelHi).
		Foreground(theme.ColorAccent).
		Bold(true)
	helpModel.Styles.ShortDesc = lipgloss.NewStyle().
		Foreground(theme.ColorText)
	helpModel.Styles.ShortSeparator = lipgloss.NewStyle().Foreground(theme.ColorMuted)
	helpModel.Styles.Ellipsis = lipgloss.NewStyle().Foreground(theme.ColorMuted)
	return helpModel
}

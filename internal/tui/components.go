package tui

import (
	"charm.land/bubbles/v2/help"
	"github.com/spance/intun/internal/tui/theme"
)

func newHelp() help.Model {
	helpModel := help.New()
	helpModel.ShortSeparator = "  "
	helpModel.Ellipsis = ""
	helpModel.Styles.ShortKey = theme.KeyStyle
	helpModel.Styles.ShortDesc = theme.ShortcutStyle
	helpModel.Styles.ShortSeparator = theme.MutedStyle
	helpModel.Styles.Ellipsis = theme.MutedStyle
	return helpModel
}

package wizard

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/theme"
)

func newTextInput(placeholder string) textinput.Model {
	input := textinput.New()
	input.Placeholder = placeholder
	input.CharLimit = 512
	input.SetWidth(48)
	styles := textinput.DefaultDarkStyles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(theme.ColorSelected)
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(theme.ColorMuted)
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(theme.ColorAccent).Bold(true)
	styles.Blurred.Text = lipgloss.NewStyle().Foreground(theme.ColorText)
	styles.Blurred.Placeholder = lipgloss.NewStyle().Foreground(theme.ColorMuted)
	styles.Cursor.Color = theme.ColorAccent
	styles.Cursor.Shape = tea.CursorBar
	styles.Cursor.Blink = true
	input.SetStyles(styles)
	return input
}

func resizeInput(input *textinput.Model, width int) {
	width = max(1, min(56, width))
	if input.Width() == width {
		return
	}
	// Bubbles updates its visible text range on cursor moves, not SetWidth.
	pos := input.Position()
	input.SetWidth(width)
	input.CursorEnd()
	input.SetCursor(pos)
}

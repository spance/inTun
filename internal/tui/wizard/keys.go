package wizard

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/tui/components"
)

func (f *tunnelForm) typeKey(key string, visible int) Result {
	items := tunnelTypeItems()
	switch key {
	case "enter":
		if f.cursor.Index >= 0 && f.cursor.Index < len(items) {
			f.beginInput(items[f.cursor.Index])
			return Result{Next: components.ScreenInputPort}
		}
	case "esc", "q":
		return Result{Next: components.ScreenSelectHost}
	default:
		f.cursor.Navigate(key, len(items), visible)
	}
	return Result{Next: components.ScreenSelectType}
}

func (f *tunnelForm) inputKey(msg tea.KeyMsg) Result {
	switch msg.String() {
	case "enter":
		return f.acceptInput()
	case "esc":
		return Result{Next: components.ScreenSelectType}
	case "ctrl+u":
		f.input = ""
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(f.input)
		f.input = f.input[:len(f.input)-size]
	default:
		f.appendInput(msg.Key().Text)
	}
	return Result{Next: components.ScreenInputPort}
}

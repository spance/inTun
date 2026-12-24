package tui

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func (f *tunnelForm) typeKey(key string, visible int) wizardResult {
	items := tunnelTypeItems()
	switch key {
	case "enter":
		if f.cursor.index >= 0 && f.cursor.index < len(items) {
			f.beginInput(items[f.cursor.index])
			return wizardResult{next: ScreenInputPort}
		}
	case "esc", "q":
		return wizardResult{next: ScreenSelectHost}
	default:
		f.cursor.navigate(key, len(items), visible)
	}
	return wizardResult{next: ScreenSelectType}
}

func (f *tunnelForm) inputKey(msg tea.KeyMsg) wizardResult {
	switch msg.String() {
	case "enter":
		return f.acceptInput()
	case "esc":
		return wizardResult{next: ScreenSelectType}
	case "ctrl+u":
		f.input = ""
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(f.input)
		f.input = f.input[:len(f.input)-size]
	default:
		f.appendInput(msg.Key().Text)
	}
	return wizardResult{next: ScreenInputPort}
}

package components

import "charm.land/bubbles/v2/key"

// Binding pairs a shortcut label with its accepted key names.
func Binding(label, description string, keys ...string) key.Binding {
	if len(keys) == 0 {
		keys = []string{label}
	}
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(label, description))
}

// NavigateKeys covers single-row, page and boundary movement.
var NavigateKeys = Binding("↑↓", "Navigate", "up", "k", "down", "j", "pgup", "pgdown", "home", "end")

// Screen identifies the underlying page independently of transient overlays.
type Screen int

const (
	ScreenMain Screen = iota
	ScreenSelectHost
	ScreenInputHost
	ScreenSelectType
	ScreenInputPort
	ScreenSFTP
)

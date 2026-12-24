package tui

import "charm.land/bubbles/v2/key"

func binding(label, description string, keys ...string) key.Binding {
	if len(keys) == 0 {
		keys = []string{label}
	}
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(label, description))
}

var fileKeys = struct {
	Close, Switch, Navigate, Open  key.Binding
	Sync, SyncDir, Preview, Rename key.Binding
	Confirm, Cancel, ClosePreview  key.Binding
}{
	Close:        binding("q", "Close", "q", "esc"),
	Switch:       binding("Tab", "Switch", "tab"),
	Navigate:     binding("↑↓", "Navigate", "up", "k", "down", "j", "pgup", "pgdown"),
	Open:         binding("Enter", "Open", "enter"),
	Sync:         binding("s", "Sync"),
	SyncDir:      binding("r", "Sync Dir"),
	Preview:      binding("v", "Preview"),
	Rename:       binding("n", "Rename"),
	Confirm:      binding("Enter", "Confirm", "enter"),
	Cancel:       binding("Esc", "Cancel", "esc"),
	ClosePreview: binding("Esc", "Close Preview", "esc", "q"),
}

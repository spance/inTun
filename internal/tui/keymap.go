package tui

import (
	"charm.land/bubbles/v2/key"
	"github.com/spance/intun/internal/tui/components"
)

var fileKeys = struct {
	Close, Switch, Navigate, Open  key.Binding
	Sync, SyncDir, Preview, Rename key.Binding
	Confirm, Cancel, ClosePreview  key.Binding
	Parent, Refresh                key.Binding
}{
	Close:        components.Binding("q", "Close", "q", "esc"),
	Switch:       components.Binding("Tab", "Switch", "tab"),
	Navigate:     components.NavigateKeys,
	Parent:       components.Binding("Backspace", "Parent", "backspace"),
	Refresh:      components.Binding("Ctrl+R", "Refresh", "ctrl+r"),
	Open:         components.Binding("Enter", "Open", "enter"),
	Sync:         components.Binding("s", "Sync"),
	SyncDir:      components.Binding("r", "Sync Dir"),
	Preview:      components.Binding("v", "Preview"),
	Rename:       components.Binding("n", "Rename"),
	Confirm:      components.Binding("Enter", "Confirm", "enter"),
	Cancel:       components.Binding("Esc", "Cancel", "esc"),
	ClosePreview: components.Binding("Esc", "Close Preview", "esc", "q"),
}

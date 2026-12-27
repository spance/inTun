package tunnels

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tunnel"
)

type tunnelAction uint8

const (
	openFiles tunnelAction = iota
	stopTunnel
	restartTunnel
	toggleLayout
	deleteTunnel
)

type actionBinding struct {
	key.Binding
	action tunnelAction
}

var (
	CreateKey    = components.Binding("c", "Create")
	reconnectKey = components.Binding("r", "Reconnect")
	QuitKey      = components.Binding("q", "Quit", "e", "q", "ctrl+c")
	fileOpenKey  = components.Binding("f", "SFTP")
	stopKey      = components.Binding("s", "Stop")
	deleteKey    = components.Binding("d", "Delete")
)

// Both dispatch and help use the same actions for the selected snapshot.
func (f Frame) actions(t tunnel.Snapshot) []actionBinding {
	items := make([]actionBinding, 0, 5)
	add := func(op tunnelAction, b key.Binding) {
		items = append(items, actionBinding{b, op})
	}
	switch t.Status {
	case tunnel.StatusRunning:
		add(openFiles, fileOpenKey)
		add(stopTunnel, stopKey)
	case tunnel.StatusConnecting:
		add(stopTunnel, stopKey)
	case tunnel.StatusStopped:
		add(restartTunnel, components.Binding("s", "Start"))
	case tunnel.StatusError:
		if t.Failure != nil && t.Failure.Code == session.FailureHostKeyNotCached {
			add(restartTunnel, components.Binding("y", "Retry"))
		}
	}
	add(restartTunnel, reconnectKey)
	layout := "Compact"
	if f.compact {
		layout = "Details"
	}
	add(toggleLayout, components.Binding("Tab", layout, "tab"))
	add(deleteTunnel, deleteKey)
	return items
}

// Shortcuts uses the same availability rules as key dispatch.
func (f Frame) Shortcuts() []key.Binding {
	items := []key.Binding{CreateKey}
	if current, ok := f.Current(); ok {
		items = append(items, components.NavigateKeys)
		if current.Status == tunnel.StatusConnecting {
			items = append(items, components.Binding("●", "Connecting"))
		}
		for _, action := range f.actions(current) {
			items = append(items, action.Binding)
		}
	}
	return append(items, QuitKey)
}

// Move sizes page jumps for the active layout.
func (l *List) Move(key string, width, height int) {
	rows := max(1, height/(minTunnelRows+1))
	if l.compact {
		rows = newTunnelGrid(width).pageSize(height)
	}
	cursor := components.Selection{Index: l.selected, Offset: l.offset}
	cursor.Navigate(key, len(l.controls.List()), rows)
	l.selected, l.offset = cursor.Index, cursor.Offset
}

// Result reports a list action and any work remaining for the application.
type Result struct {
	Handled bool
	Open    *tunnel.Snapshot
	Notice  string
}

// Key resolves a binding against the current tunnel ID at dispatch time.
func (l *List) Key(msg tea.KeyMsg) Result {
	frame := l.Frame()
	current, ok := frame.Current()
	if !ok {
		if key.Matches(msg, fileOpenKey, stopKey, deleteKey, reconnectKey) {
			return Result{Handled: true, Notice: "No tunnel selected"}
		}
		return Result{}
	}
	for _, item := range frame.actions(current) {
		if !key.Matches(msg, item.Binding) {
			continue
		}
		result := Result{Handled: true}
		var err error
		switch item.action {
		case toggleLayout:
			l.compact = !l.compact
			return Result{}
		case openFiles:
			result.Open = &current
		case stopTunnel:
			err = l.controls.Stop(current.ID)
		case restartTunnel:
			err = l.controls.Restart(current.ID)
		case deleteTunnel:
			if err = l.controls.Delete(current.ID); err == nil {
				l.selected = max(0, l.selected-1)
				delete(l.history, current.ID)
			}
		}
		if err != nil {
			result.Notice = err.Error()
		}
		return result
	}
	switch {
	case key.Matches(msg, fileOpenKey):
		return Result{Handled: true, Notice: "Tunnel must be running to use SFTP"}
	case key.Matches(msg, stopKey):
		return Result{Handled: true, Notice: "Use [r] to reconnect"}
	}
	return Result{}
}

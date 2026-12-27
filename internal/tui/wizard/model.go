package wizard

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
)

type recentForwards func(string, session.SSHConfig) []session.ForwardSpec

// Model keeps form edits separate from previously successful mappings.
type Model struct {
	picker hostPicker
	form   tunnelForm
	recent recentForwards
	manual bool
}

// Only the application commits a completed draft to the tunnel manager.
type Result struct {
	Next   components.Screen
	Cmd    tea.Cmd
	Err    error
	Submit *Draft
}

// Draft pairs a selected profile with one validated mapping.
type Draft struct {
	Host config.Host
	Spec session.ForwardSpec
}

// New defers recent mapping lookup until selection. A nil lookup disables history.
func New(hosts []config.Host, recent recentForwards) Model {
	return Model{picker: newHostPicker(hosts), recent: recent}
}

// Begin starts host selection, or manual entry when no aliases are configured.
func (w *Model) Begin() Result {
	w.picker.clearFilter()
	w.picker.filtering = false
	if len(w.picker.hosts) == 0 {
		return w.picker.beginManual()
	}
	return Result{Next: components.ScreenSelectHost}
}

// Resize refits both inputs and list selections without losing edits.
func (w *Model) Resize(width, height int) {
	resizeInput(&w.picker.filter, width-8)
	resizeInput(&w.picker.manual, width-12) // panel, SSH prompt and cursor
	w.picker.cursor.Fit(len(w.picker.matches), hostSelectVisibleItems(height))
	w.form.cursor.Fit(len(tunnelTypeItems()), selectListVisibleItems(height, typeListHeight))
}

// Key routes keys to the pending confirmation before the underlying form.
func (w *Model) Key(screen components.Screen, msg tea.KeyMsg, height int) Result {
	if w.form.pending != nil {
		return w.form.confirm(msg.String())
	}
	switch screen {
	case components.ScreenSelectHost, components.ScreenInputHost:
		host, result := w.picker.key(screen, msg, hostSelectVisibleItems(height))
		if host == nil {
			return result
		}
		w.manual = screen == components.ScreenInputHost
		var defaults []session.ForwardSpec
		if w.recent != nil {
			defaults = w.recent(host.Name, host.SSHConfig())
		}
		w.form = newTunnelForm(*host, defaults, height)
		return Result{Next: components.ScreenSelectType}
	case components.ScreenSelectType:
		result := w.form.typeKey(msg.String(), selectListVisibleItems(height, typeListHeight))
		if result.Next == components.ScreenSelectHost {
			switch {
			case w.manual:
				result.Next = components.ScreenInputHost
				result.Cmd = w.picker.manual.Focus()
			case w.picker.filter.Value() != "":
				w.picker.filtering = true
				result.Cmd = w.picker.filter.Focus()
			}
		}
		return result
	case components.ScreenInputPort:
		return w.form.inputKey(msg)
	}
	return Result{Next: screen}
}

// Paste edits the active field without accepting the draft.
func (w *Model) Paste(screen components.Screen, msg tea.PasteMsg) tea.Cmd {
	if w.form.pending != nil {
		return nil
	}
	switch screen {
	case components.ScreenInputHost:
		return w.picker.editManual(msg)
	case components.ScreenSelectHost:
		if w.picker.filtering {
			return w.picker.editFilter(msg)
		}
	case components.ScreenInputPort:
		w.form.appendInput(msg.Content)
	}
	return nil
}

// View renders the current step without committing it.
func (w *Model) View(screen components.Screen, width, height int) string {
	switch screen {
	case components.ScreenSelectHost:
		return w.picker.view(width, height)
	case components.ScreenInputHost:
		return w.picker.manualView(width, height)
	case components.ScreenSelectType:
		return w.form.typeView(width, height)
	case components.ScreenInputPort:
		return w.form.portView(width, height)
	}
	return ""
}

// Shortcuts reports actions for the active step and filter mode.
func (w *Model) Shortcuts(screen components.Screen) []key.Binding {
	back := components.Binding("Esc", "Back", "esc")
	navigate := components.NavigateKeys
	choose := components.Binding("Enter", "Select", "enter")
	switch screen {
	case components.ScreenSelectHost:
		if w.picker.filtering {
			return []key.Binding{choose, navigate, components.Binding("Esc", "Clear", "esc")}
		}
		return []key.Binding{choose, navigate, components.Binding("/", "Filter"), components.Binding("m", "Manual"), back}
	case components.ScreenInputHost:
		return []key.Binding{components.Binding("Enter", "Continue", "enter"), back}
	case components.ScreenSelectType:
		return []key.Binding{choose, navigate, back}
	case components.ScreenInputPort:
		return []key.Binding{components.Binding("Enter", "Confirm", "enter"), components.Binding("Ctrl+U", "Clear", "ctrl+u"), back}
	default:
		return nil
	}
}

// Filtering reports whether printable input belongs to the host search.
func (w *Model) Filtering() bool { return w.picker.filtering }

// Confirming reports whether the pending bind owns input.
func (w *Model) Confirming() bool { return w.form.pending != nil }

// Confirmation renders the exact bind currently awaiting approval.
func (w *Model) Confirmation(width int) components.ModalView { return w.form.confirmation(width) }

// Input returns the current address field.
func (w *Model) Input() string { return w.form.input }

// Forward returns a copy of the draft forward.
func (w *Model) Forward() session.ForwardSpec { return w.form.Spec }

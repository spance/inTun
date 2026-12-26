package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
)

type recentForwards func(string, session.SSHConfig) []session.ForwardSpec

type tunnelWizard struct {
	picker hostPicker
	form   tunnelForm
	recent recentForwards
	manual bool
}

// Only the application commits a completed draft to the tunnel manager.
type wizardResult struct {
	next   Screen
	cmd    tea.Cmd
	err    error
	submit *tunnelDraft
}

type tunnelDraft struct {
	host config.Host
	spec session.ForwardSpec
}

func newTunnelWizard(hosts []config.Host, recent recentForwards) tunnelWizard {
	return tunnelWizard{picker: newHostPicker(hosts), recent: recent}
}

func (w *tunnelWizard) begin() wizardResult {
	w.picker.clearFilter()
	w.picker.filtering = false
	if len(w.picker.hosts) == 0 {
		return w.picker.beginManual()
	}
	return wizardResult{next: ScreenSelectHost}
}

func (w *tunnelWizard) resize(width, height int) {
	resizeInput(&w.picker.filter, width-8)
	resizeInput(&w.picker.manual, width-12) // panel, SSH prompt and cursor
	w.picker.cursor.fit(len(w.picker.matches), hostSelectVisibleItems(height))
	w.form.cursor.fit(len(tunnelTypeItems()), selectListVisibleItems(height, typeListHeight))
}

func (w *tunnelWizard) key(screen Screen, msg tea.KeyMsg, height int) wizardResult {
	if w.form.pending != nil {
		return w.form.confirm(msg.String())
	}
	switch screen {
	case ScreenSelectHost, ScreenInputHost:
		host, result := w.picker.key(screen, msg, hostSelectVisibleItems(height))
		if host == nil {
			return result
		}
		w.manual = screen == ScreenInputHost
		w.form = newTunnelForm(*host, w.recent(host.Name, host.SSHConfig()), height)
		return wizardResult{next: ScreenSelectType}
	case ScreenSelectType:
		result := w.form.typeKey(msg.String(), selectListVisibleItems(height, typeListHeight))
		if result.next == ScreenSelectHost {
			switch {
			case w.manual:
				result.next = ScreenInputHost
				result.cmd = w.picker.manual.Focus()
			case w.picker.filter.Value() != "":
				w.picker.filtering = true
				result.cmd = w.picker.filter.Focus()
			}
		}
		return result
	case ScreenInputPort:
		return w.form.inputKey(msg)
	}
	return wizardResult{next: screen}
}

func (w *tunnelWizard) paste(screen Screen, msg tea.PasteMsg) tea.Cmd {
	if w.form.pending != nil {
		return nil
	}
	switch screen {
	case ScreenInputHost:
		return w.picker.editManual(msg)
	case ScreenSelectHost:
		if w.picker.filtering {
			return w.picker.editFilter(msg)
		}
	case ScreenInputPort:
		w.form.appendInput(msg.Content)
	}
	return nil
}

func (w *tunnelWizard) view(screen Screen, width, height int) string {
	switch screen {
	case ScreenSelectHost:
		return w.picker.view(width, height)
	case ScreenInputHost:
		return w.picker.manualView(width, height)
	case ScreenSelectType:
		return w.form.typeView(width, height)
	case ScreenInputPort:
		return w.form.portView(width, height)
	}
	return ""
}

func (m *Model) applyWizard(result wizardResult) tea.Cmd {
	m.screen, m.err = result.next, result.err
	if draft := result.submit; draft != nil {
		cfg := draft.host.SSHConfig()
		spec := draft.spec
		created, err := m.manager.CreateWithProtocol(draft.host.Name, &cfg, spec.Type, spec.Protocol, spec.LocalAddr, spec.RemoteAddr)
		m.err = err
		if created != nil {
			for index, item := range m.list.controls.List() {
				if item.ID == created.ID() {
					m.list.selected = index
					break
				}
			}
		}
	}
	return result.cmd
}

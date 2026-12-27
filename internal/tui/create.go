package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/tui/wizard"
	"github.com/spance/intun/internal/tunnel"
)

func (m *Model) applyWizard(result wizard.Result) tea.Cmd {
	m.screen, m.err = result.Next, result.Err
	if draft := result.Submit; draft != nil {
		cfg := draft.Host.SSHConfig()
		spec := draft.Spec
		created, err := m.manager.Create(tunnel.CreateRequest{Name: draft.Host.Name, Profile: &cfg, Forward: spec})
		m.err = err
		if created != nil {
			for index, item := range m.manager.List() {
				if item.ID == created.ID() {
					m.list.Select(index)
					break
				}
			}
		}
	}
	return result.Cmd
}

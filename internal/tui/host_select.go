package tui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
)

type hostPicker struct {
	hosts, matches []config.Host
	search         []string
	cursor         selection
	filter, manual textinput.Model
	filtering      bool
}

func newHostPicker(hosts []config.Host) hostPicker {
	return hostPicker{
		hosts: hosts, matches: hosts,
		filter: newTextInput("alias, host, user or label"),
		manual: newTextInput("user@host:port"),
	}
}

func (p *hostPicker) beginManual() wizardResult {
	p.manual.Reset()
	p.manual.Prompt = "SSH  "
	return wizardResult{next: ScreenInputHost, cmd: p.manual.Focus()}
}

func (p *hostPicker) key(screen Screen, msg tea.KeyMsg, visible int) (*config.Host, wizardResult) {
	if screen == ScreenInputHost {
		return p.manualKey(msg)
	}
	result := wizardResult{next: ScreenSelectHost}
	key := msg.String()
	switch {
	case p.filtering && key == "esc":
		p.filter.Blur()
		p.filtering = false
		p.clearFilter()
	case p.filtering && msg.Key().Text != "":
		result.cmd = p.editFilter(msg)
	case key == "enter":
		if p.cursor.index >= 0 && p.cursor.index < len(p.matches) {
			p.filtering = false
			p.filter.Blur()
			return &p.matches[p.cursor.index], result
		}
	case !p.filtering && key == "/":
		p.clearFilter()
		p.filtering = true
		result.cmd = p.filter.Focus()
	case !p.filtering && key == "m":
		return nil, p.beginManual()
	case !p.filtering && (key == "esc" || key == "q"):
		result.next = ScreenMain
	default:
		if !p.cursor.navigate(key, len(p.matches), visible) && p.filtering {
			result.cmd = p.editFilter(msg)
		}
	}
	return nil, result
}

func (p *hostPicker) manualKey(msg tea.KeyMsg) (*config.Host, wizardResult) {
	result := wizardResult{next: ScreenInputHost}
	switch msg.String() {
	case "enter":
		host, err := parseManualSSHHost(p.manual.Value())
		if err != nil {
			result.err = err
			return nil, result
		}
		p.manual.Blur()
		return &host, result
	case "esc":
		p.manual.Blur()
		result.next = ScreenSelectHost
		if len(p.hosts) == 0 {
			result.next = ScreenMain
		}
	default:
		result.cmd = p.editManual(msg)
	}
	return nil, result
}

func (p *hostPicker) editManual(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.manual, cmd = p.manual.Update(msg)
	return cmd
}

func (p *hostPicker) clearFilter() {
	p.filter.Reset()
	p.matches = p.hosts
	p.cursor = selection{}
}

func (p *hostPicker) editFilter(msg tea.Msg) tea.Cmd {
	before := p.filter.Value()
	var cmd tea.Cmd
	p.filter, cmd = p.filter.Update(msg)
	if p.filter.Value() == before {
		return cmd
	}
	p.cursor = selection{}
	query := strings.ToLower(strings.TrimSpace(p.filter.Value()))
	if query == "" {
		p.matches = p.hosts
		return cmd
	}
	// Normalize once on first search. Views and cursor movements reuse the matches.
	if p.search == nil {
		p.search = make([]string, len(p.hosts))
		for i, h := range p.hosts {
			p.search[i] = strings.ToLower(strings.Join([]string{h.Name, h.Hostname, h.User, strings.Join(h.Labels, " ")}, "\x00"))
		}
	}
	p.matches = nil
	for i, value := range p.search {
		if strings.Contains(value, query) {
			p.matches = append(p.matches, p.hosts[i])
		}
	}
	return cmd
}

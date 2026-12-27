package wizard

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/tui/components"
)

type hostPicker struct {
	hosts, matches []config.Host
	search         []string
	cursor         components.Selection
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

func (p *hostPicker) beginManual() Result {
	p.manual.Reset()
	p.manual.Prompt = "SSH  "
	return Result{Next: components.ScreenInputHost, Cmd: p.manual.Focus()}
}

func (p *hostPicker) key(screen components.Screen, msg tea.KeyMsg, visible int) (*config.Host, Result) {
	if screen == components.ScreenInputHost {
		return p.manualKey(msg)
	}
	result := Result{Next: components.ScreenSelectHost}
	key := msg.String()
	switch {
	case p.filtering && key == "esc":
		p.filter.Blur()
		p.filtering = false
		p.clearFilter()
	case p.filtering && msg.Key().Text != "":
		result.Cmd = p.editFilter(msg)
	case key == "enter":
		if p.cursor.Index >= 0 && p.cursor.Index < len(p.matches) {
			p.filtering = false
			p.filter.Blur()
			return &p.matches[p.cursor.Index], result
		}
	case !p.filtering && key == "/":
		p.clearFilter()
		p.filtering = true
		result.Cmd = p.filter.Focus()
	case !p.filtering && key == "m":
		return nil, p.beginManual()
	case !p.filtering && (key == "esc" || key == "q"):
		result.Next = components.ScreenMain
	default:
		if !p.cursor.Navigate(key, len(p.matches), visible) && p.filtering {
			result.Cmd = p.editFilter(msg)
		}
	}
	return nil, result
}

func (p *hostPicker) manualKey(msg tea.KeyMsg) (*config.Host, Result) {
	result := Result{Next: components.ScreenInputHost}
	switch msg.String() {
	case "enter":
		host, err := config.ParseManualHost(p.manual.Value())
		if err != nil {
			result.Err = err
			return nil, result
		}
		p.manual.Blur()
		return &host, result
	case "esc":
		p.manual.Blur()
		result.Next = components.ScreenSelectHost
		if len(p.hosts) == 0 {
			result.Next = components.ScreenMain
		}
	default:
		result.Cmd = p.editManual(msg)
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
	p.cursor = components.Selection{}
}

func (p *hostPicker) editFilter(msg tea.Msg) tea.Cmd {
	before := p.filter.Value()
	var cmd tea.Cmd
	p.filter, cmd = p.filter.Update(msg)
	if p.filter.Value() == before {
		return cmd
	}
	p.cursor = components.Selection{}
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

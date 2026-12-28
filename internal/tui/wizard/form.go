package wizard

import (
	"fmt"
	"net"
	"strings"

	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
)

type tunnelInputTarget int

const (
	tunnelInputLocal tunnelInputTarget = iota
	tunnelInputRemote
)

type tunnelInputStep struct {
	label     string
	errorName string
	allowHost bool
	target    tunnelInputTarget
}

type tunnelForm struct {
	Draft
	cursor   components.Selection
	defaults []session.ForwardSpec
	input    string
	step     int
	pending  *Draft
}

func newTunnelForm(host config.Host, defaults []session.ForwardSpec, height int) tunnelForm {
	m := tunnelForm{Draft: Draft{Host: host}, defaults: defaults}
	if len(m.defaults) > 0 {
		last := m.defaults[0]
		for index, item := range tunnelTypeItems() {
			if item.t == last.Type && item.p == last.Protocol {
				m.cursor.Index = index
				break
			}
		}
	}
	m.cursor.Fit(len(tunnelTypeItems()), selectListVisibleItems(height, typeListHeight))
	return m
}

func (m *tunnelForm) beginInput(item typeItem) {
	m.Spec = session.ForwardSpec{Type: item.t, Protocol: item.p}
	m.step = 0
	m.fillInput()
}

func (m *tunnelForm) fillInput() {
	m.input = ""
	step, ok := m.currentTunnelInputStep()
	if !ok {
		return
	}
	if spec, ok := m.recentMapping(m.Spec.Type, m.Spec.Protocol); ok {
		m.input = step.defaultValue(spec)
	}
}

func (m tunnelForm) recentMapping(mode session.TunnelType, protocol session.NetworkProtocol) (session.ForwardSpec, bool) {
	for _, spec := range m.defaults {
		if spec.Type == mode && spec.Protocol == protocol {
			return spec, true
		}
	}
	return session.ForwardSpec{}, false
}

func (step tunnelInputStep) defaultValue(spec session.ForwardSpec) string {
	address := spec.LocalAddr
	if step.target == tunnelInputRemote {
		address = spec.RemoteAddr
	}
	if filterTunnelInput(address, true) != address {
		return ""
	}
	normalized, err := session.ParseForwardAddress(address, session.ForwardAddressOptions{AllowHost: true})
	if err != nil {
		return ""
	}
	if step.allowHost {
		return normalized
	}
	// The port-only form can represent a saved bind only when it uses the default host.
	_, port, _ := net.SplitHostPort(normalized)
	defaultBind, _ := session.ParseForwardAddress(port, session.ForwardAddressOptions{})
	if defaultBind == normalized {
		return port
	}
	return ""
}

func filterTunnelInput(value string, allowHost bool) string {
	return strings.Map(func(r rune) rune {
		if validPortInputRune(r, allowHost) {
			return r
		}
		return -1
	}, value)
}

func (m *tunnelForm) appendInput(value string) {
	if step, ok := m.currentTunnelInputStep(); ok {
		if text := filterTunnelInput(value, step.allowHost); text != "" {
			m.input += text
		}
	}
}

func (m tunnelForm) tunnelInputSteps() []tunnelInputStep {
	switch m.Spec.Type {
	case session.Dynamic:
		return []tunnelInputStep{{
			label:     "SOCKS Proxy Port",
			errorName: "SOCKS proxy port",
			target:    tunnelInputLocal,
		}}
	case session.Remote:
		return []tunnelInputStep{
			{label: "Local Target (host:port or port)", errorName: "local target", allowHost: true, target: tunnelInputLocal},
			{label: "Remote Listen (host:port or port)", errorName: "remote listen", allowHost: true, target: tunnelInputRemote},
		}
	default:
		return []tunnelInputStep{
			{label: "Local Listen (host:port or port)", errorName: "local listen", allowHost: true, target: tunnelInputLocal},
			{label: "Remote Target (host:port or port)", errorName: "remote target", allowHost: true, target: tunnelInputRemote},
		}
	}
}

func (m tunnelForm) currentTunnelInputStep() (tunnelInputStep, bool) {
	steps := m.tunnelInputSteps()
	if m.step < 0 || m.step >= len(steps) {
		return tunnelInputStep{}, false
	}
	return steps[m.step], true
}

func (m *tunnelForm) acceptInput() Result {
	step, ok := m.currentTunnelInputStep()
	if !ok {
		return Result{Next: components.ScreenInputPort, Err: fmt.Errorf("invalid tunnel input step")}
	}
	normalized, err := session.ParseForwardAddress(m.input, session.ForwardAddressOptions{AllowHost: step.allowHost})
	if err != nil {
		return Result{Next: components.ScreenInputPort, Err: fmt.Errorf("invalid %s: %s", step.errorName, m.input)}
	}
	if step.target == tunnelInputLocal {
		m.Spec.LocalAddr = normalized
	} else {
		m.Spec.RemoteAddr = normalized
	}

	steps := m.tunnelInputSteps()
	if m.step+1 < len(steps) {
		m.step++
		m.fillInput()
		return Result{Next: components.ScreenInputPort}
	}
	draft := m.Draft
	if draft.Spec.Type == session.Remote && draft.Spec.Protocol == session.UDP && remoteUDPBindRequiresConfirmation(draft.Spec.RemoteAddr) {
		m.pending = &draft
		return Result{Next: components.ScreenInputPort}
	}
	return Result{Next: components.ScreenMain, Submit: &draft}
}

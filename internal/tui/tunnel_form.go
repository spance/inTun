package tui

import (
	"fmt"
	"net"
	"strings"

	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/platform"
	"github.com/spance/intun/internal/tunnel"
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

func (m *Model) selectTunnelHost(host config.Host) {
	m.selectedHost = host
	m.err = nil
	m.screen = ScreenSelectType
	m.forwardDefaults = m.manager.RecentForwards(host.Name, *m.buildSSHConfig())
	m.typeCursor = 0
	if len(m.forwardDefaults) > 0 {
		last := m.forwardDefaults[0]
		for index, item := range tunnelTypeItems() {
			if item.t == last.Type && item.p == last.Protocol {
				m.typeCursor = index
				break
			}
		}
	}
	m.typeScroll = clampScroll(m.typeCursor, 0, selectListVisibleItems(m.height, typeListHeight))
}

func (m *Model) beginTunnelInput(item typeItem) {
	m.selectedType = item.t
	m.selectedProtocol = item.p
	m.screen = ScreenInputPort
	m.localPort = ""
	m.remotePort = ""
	m.inputMode = 0
	m.err = nil
	m.fillTunnelInput()
}

func (m *Model) fillTunnelInput() {
	m.portInput = ""
	step, ok := m.currentTunnelInputStep()
	if !ok {
		return
	}
	for _, spec := range m.forwardDefaults {
		if spec.Type == m.selectedType && spec.Protocol == m.selectedProtocol {
			m.portInput = step.defaultValue(spec)
			return
		}
	}
}

func (step tunnelInputStep) defaultValue(spec platform.ForwardSpec) string {
	address := spec.LocalAddr
	if step.target == tunnelInputRemote {
		address = spec.RemoteAddr
	}
	if filterTunnelInput(address, true) != address {
		return ""
	}
	normalized, err := platform.ParseForwardAddress(address, platform.ForwardAddressOptions{AllowHost: true})
	if err != nil {
		return ""
	}
	if step.allowHost {
		return normalized
	}
	// The port-only form can represent a saved bind only when it uses the default host.
	_, port, _ := net.SplitHostPort(normalized)
	defaultBind, _ := platform.ParseForwardAddress(port, platform.ForwardAddressOptions{})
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

func (m *Model) appendTunnelInput(value string) {
	if step, ok := m.currentTunnelInputStep(); ok {
		if text := filterTunnelInput(value, step.allowHost); text != "" {
			m.portInput += text
			m.err = nil
		}
	}
}

func (m Model) tunnelInputSteps() []tunnelInputStep {
	switch m.selectedType {
	case tunnel.Dynamic:
		return []tunnelInputStep{{
			label:     "SOCKS Proxy Port",
			errorName: "SOCKS proxy port",
			target:    tunnelInputLocal,
		}}
	case tunnel.Remote:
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

func (m Model) currentTunnelInputStep() (tunnelInputStep, bool) {
	steps := m.tunnelInputSteps()
	if m.inputMode < 0 || m.inputMode >= len(steps) {
		return tunnelInputStep{}, false
	}
	return steps[m.inputMode], true
}

func (m Model) acceptTunnelInput() (Model, bool) {
	step, ok := m.currentTunnelInputStep()
	if !ok {
		m.err = fmt.Errorf("invalid tunnel input step")
		return m, false
	}
	normalized, err := platform.ParseForwardAddress(m.portInput, platform.ForwardAddressOptions{AllowHost: step.allowHost})
	if err != nil {
		m.err = fmt.Errorf("invalid %s: %s", step.errorName, m.portInput)
		return m, false
	}
	m.err = nil
	if step.target == tunnelInputLocal {
		m.localPort = normalized
	} else {
		m.remotePort = normalized
	}

	steps := m.tunnelInputSteps()
	if m.inputMode+1 < len(steps) {
		m.inputMode++
		m.fillTunnelInput()
		return m, false
	}
	return m, true
}

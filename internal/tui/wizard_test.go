package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tunnel"
)

func TestModelNoHostsOpensManualConnection(t *testing.T) {
	m := newTestModel([]config.Host{})
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	if m.err != nil || m.screen != components.ScreenInputHost || !m.editing() {
		t.Fatalf("'c' with no hosts should open manual input, screen=%v err=%v focused=%v", m.screen, m.err, m.editing())
	}
}

func TestSelectedHostProfile(t *testing.T) {
	host := config.Host{
		Hostname:     "example.com",
		Port:         "2222",
		User:         "alice",
		IdentityFile: "~/.ssh/custom",
	}

	cfg := host.SSHConfig()
	if cfg.Host != "example.com" || cfg.Port != "2222" || cfg.User != "alice" || cfg.IdentityFile != "~/.ssh/custom" {
		t.Fatalf("buildSSHConfig = %#v", cfg)
	}
}

func TestViewPortInputScreen(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = components.ScreenInputPort
	m = updateModel(m, keyMsg("808"))

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Port") {
		t.Error("Port input screen should show 'Port'")
	}
	if !strings.Contains(clean, "808") {
		t.Error("Port input screen should show current input")
	}
}

func TestViewHostSelectScreen(t *testing.T) {
	hosts := []config.Host{
		{Name: "host1", Hostname: "host1.com", User: "user1"},
		{Name: "host2", Hostname: "host2.com", User: "user2"},
	}
	m := NewModel(hosts, tunnel.NewManager(tunnel.Dependencies{}), make(session.Prompts, 10), "v1.0.0")
	m.width = 100
	m.height = 30
	m.screen = components.ScreenSelectHost

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Select Host") {
		t.Error("Host select screen should show 'Select Host'")
	}
	if !strings.Contains(clean, "host1") {
		t.Error("Host select screen should show host name")
	}
}

func TestViewTypeSelectScreen(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = components.ScreenSelectType

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Select Tunnel Type") {
		t.Error("Type select screen should show title")
	}
	if !strings.Contains(clean, "Local") {
		t.Error("Type select screen should show Local option")
	}
	if !strings.Contains(clean, "Remote") {
		t.Error("Type select screen should show Remote option")
	}
	if !strings.Contains(clean, "Dynamic") {
		t.Error("Type select screen should show Dynamic option")
	}
	if !strings.Contains(clean, "Local UDP") {
		t.Error("Type select screen should show Local UDP option")
	}
	if !strings.Contains(clean, "Remote UDP") {
		t.Error("Type select screen should show Remote UDP option")
	}
}

func TestWizardCompactScreensKeepInputAndShortcutsVisible(t *testing.T) {
	for _, screen := range []components.Screen{components.ScreenSelectHost, components.ScreenInputHost, components.ScreenSelectType, components.ScreenInputPort} {
		m := newTestModel([]config.Host{{Name: "target"}})
		m.screen = screen
		m.resize(120, 32)
		want := ""
		switch screen {
		case components.ScreenSelectHost:
			m = updateModel(m, keyMsg("/"))
			m = updateModel(m, tea.PasteMsg{Content: strings.Repeat("filter", 15)})
			want = "No matching hosts"
		case components.ScreenInputHost:
			m.screen = components.ScreenSelectHost
			m = updateModel(m, keyMsg("m"))
			m = updateModel(m, tea.PasteMsg{Content: strings.Repeat("host", 30) + ":2222"})
			m.err = fmt.Errorf("invalid destination")
			want = ":2222"
		case components.ScreenSelectType:
			m = updateModel(m, keyDown())
			want = "Local UDP"
		case components.ScreenInputPort:
			m = updateModel(m, keyMsg("3000"))
			m = updateModel(m, keyEnter())
			m = updateModel(m, keyEnter())
			want = "Error: invalid"
		}
		for _, size := range [][2]int{{32, 8}, {40, 10}, {52, 12}, {90, 24}} {
			m.resize(size[0], size[1])
			view := m.View().Content
			body := stripANSI(view)
			lines := strings.Split(body, "\n")
			if lipgloss.Width(view) > m.width || len(lines) != m.height || !strings.Contains(body, want) || !strings.Contains(lines[len(lines)-1], "Enter") {
				t.Errorf("%s %dx%d:\n%s", m.screenName(), m.width, m.height, body)
			}
		}
		_ = m.Close()
	}
}

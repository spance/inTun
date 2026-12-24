package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func TestHostSelectScrollsLongList(t *testing.T) {
	hosts := make([]config.Host, 40)
	for i := range hosts {
		hosts[i] = config.Host{
			Name:     fmt.Sprintf("host-%02d", i),
			Hostname: fmt.Sprintf("host-%02d.example.com", i),
			User:     "user",
			Port:     "22",
		}
	}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 20
	m.screen = ScreenSelectHost

	visible := hostSelectVisibleItems(m.height)
	if visible >= len(hosts) {
		t.Fatalf("visible items = %d, want fewer than host count", visible)
	}

	m = updateModel(m, keyPgDown())
	if m.create.picker.cursor.index != visible {
		t.Fatalf("hostCursor = %d, want %d after PgDown", m.create.picker.cursor.index, visible)
	}
	if m.create.picker.cursor.offset == 0 {
		t.Fatal("hostScroll should move after PgDown")
	}

	clean := stripANSI(m.create.picker.view(m.width, m.height))
	if !strings.Contains(clean, fmt.Sprintf("%d-", m.create.picker.cursor.offset+1)) {
		t.Fatalf("host list should render scroll range, got:\n%s", clean)
	}

	m = updateModel(m, keyPgUp())
	if m.create.picker.cursor.index != 0 {
		t.Fatalf("hostCursor = %d, want 0 after PgUp", m.create.picker.cursor.index)
	}
}

func TestModelNoHostsOpensManualConnection(t *testing.T) {
	m := newTestModel([]config.Host{})
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	if m.err != nil || m.screen != ScreenInputHost || !m.create.picker.manual.Focused() {
		t.Fatalf("'c' with no hosts should open manual input, screen=%v err=%v focused=%v", m.screen, m.err, m.create.picker.manual.Focused())
	}
}

func TestSelectedHostProfile(t *testing.T) {
	m := newTestModel(nil)
	m.create.form.host = config.Host{
		Hostname:     "example.com",
		Port:         "2222",
		User:         "alice",
		IdentityFile: "~/.ssh/custom",
	}

	cfg := m.create.form.host.SSHConfig()
	if cfg.Host != "example.com" || cfg.Port != "2222" || cfg.User != "alice" || cfg.IdentityFile != "~/.ssh/custom" {
		t.Fatalf("buildSSHConfig = %#v", cfg)
	}
}

func TestViewPortInputScreen(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenInputPort
	m.create.form.input = "808"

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
	m.screen = ScreenSelectHost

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
	m.screen = ScreenSelectType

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

func TestHostFilterOwnsPrintableNavigationKeysAndPaste(t *testing.T) {
	hosts := []config.Host{{Name: "jump"}, {Name: "jump-kit"}, {Name: "another"}}
	picker := newHostPicker(hosts)
	for _, key := range []string{"/", "j", "u", "m", "p", "-", "k"} {
		picker.key(ScreenSelectHost, keyMsg(key), 2)
	}
	if picker.filter.Value() != "jump-k" || len(picker.matches) != 1 {
		t.Fatalf("filter=%q matches=%d", picker.filter.Value(), len(picker.matches))
	}
	picker.editFilter(tea.PasteMsg{Content: "it"})
	selected, _ := picker.key(ScreenSelectHost, keyEnter(), 2)
	if selected == nil || selected.Name != "jump-kit" || picker.filtering {
		t.Fatalf("selection: %+v", selected)
	}
	picker.key(ScreenSelectHost, keyMsg("/"), 2)
	picker.key(ScreenSelectHost, keyMsg("j"), 2)
	picker.key(ScreenSelectHost, keyDown(), 2)
	if picker.cursor.index != 1 {
		t.Fatal("arrow keys should still move while filtering")
	}
	picker.key(ScreenSelectHost, keyEsc(), 2)
	if picker.filtering || len(picker.matches) != len(hosts) || picker.cursor != (selection{}) {
		t.Fatal("Esc did not restore all hosts")
	}
}

func TestWizardManualHostHistoryAndApprovalSnapshot(t *testing.T) {
	saved := session.ForwardSpec{Type: session.Remote, Protocol: session.UDP, LocalAddr: "127.0.0.1:1024", RemoteAddr: "0.0.0.0:9080"}
	w := newTunnelWizard(nil, func(name string, cfg session.SSHConfig) []session.ForwardSpec {
		if name != "example.com" || cfg.User != "test" || cfg.Port != "2222" {
			t.Fatalf("wrong profile %s", name)
		}
		return []session.ForwardSpec{saved}
	})
	result := w.begin()
	w.paste(result.next, tea.PasteMsg{Content: "test@example.com:2222"})
	for _, want := range []Screen{ScreenSelectType, ScreenInputPort, ScreenInputPort, ScreenInputPort} {
		result = w.key(result.next, keyEnter(), 25)
		if result.err != nil || result.next != want || result.submit != nil {
			t.Fatalf("unexpected transition: %+v", result)
		}
	}
	if w.form.pending == nil {
		t.Fatal("non-loopback UDP requires confirmation")
	}
	w.paste(result.next, tea.PasteMsg{Content: "1"})
	if w.form.input != saved.RemoteAddr {
		t.Fatal("paste changed a pending bind")
	}
	w.form.spec.RemoteAddr = "0.0.0.0:9999"
	w.form.host.Name = "different"
	result = w.key(result.next, keyEnter(), 25)
	if result.submit == nil || result.submit.spec != saved || result.submit.host.Name != "example.com" || w.form.pending != nil {
		t.Fatalf("did not submit the original draft: %+v", result.submit)
	}
}

func TestPickerLongLabelsStayInsideSelectionRows(t *testing.T) {
	name := strings.Repeat("very-long-name", 6)
	picker := newHostPicker([]config.Host{{Name: name, Labels: []string{strings.Repeat("label", 18), "extra"}}})
	for _, width := range []int{32, 53, 120} {
		body := picker.view(width, 20)
		if lipgloss.Width(body) > width || lipgloss.Height(body) != 5 || !strings.Contains(stripANSI(body), "label") {
			t.Fatalf("width=%d: %q", width, stripANSI(body))
		}
	}
}

func TestWizardCompactScreensKeepInputAndShortcutsVisible(t *testing.T) {
	for _, screen := range []Screen{ScreenSelectHost, ScreenInputHost, ScreenSelectType, ScreenInputPort} {
		m := newTestModel([]config.Host{{Name: "target"}})
		m.screen = screen
		m.resize(120, 32)
		want := ""
		switch screen {
		case ScreenSelectHost:
			m = updateModel(m, keyMsg("/"))
			m = updateModel(m, tea.PasteMsg{Content: strings.Repeat("filter", 15)})
			want = "No matching hosts"
		case ScreenInputHost:
			m.applyWizard(m.create.picker.beginManual())
			m = updateModel(m, tea.PasteMsg{Content: strings.Repeat("host", 30) + ":2222"})
			m.err = fmt.Errorf("invalid destination")
			want = ":2222"
		case ScreenSelectType:
			m = updateModel(m, keyDown())
			want = "Local UDP"
		case ScreenInputPort:
			m.create.form.spec.LocalAddr = "127.0.0.1:3000"
			m.create.form.step = 1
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

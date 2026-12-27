package wizard

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
)

func keyMsg(s string) tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Text: s, Code: []rune(s)[0]})
}

func keyEnter() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})
}

func keyEsc() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc})
}

func keyDown() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyDown})
}

func keyPgDown() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyPgDown})
}

func keyPgUp() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyPgUp})
}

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
	m := newHostPicker(hosts)

	visible := hostSelectVisibleItems(20)
	if visible >= len(hosts) {
		t.Fatalf("visible items = %d, want fewer than host count", visible)
	}

	m.key(components.ScreenSelectHost, keyPgDown(), visible)
	if m.cursor.Index != visible {
		t.Fatalf("hostCursor = %d, want %d after PgDown", m.cursor.Index, visible)
	}
	if m.cursor.Offset == 0 {
		t.Fatal("hostScroll should move after PgDown")
	}

	clean := ansi.Strip(m.view(100, 20))
	if !strings.Contains(clean, fmt.Sprintf("%d-", m.cursor.Offset+1)) {
		t.Fatalf("host list should render scroll range, got:\n%s", clean)
	}

	m.key(components.ScreenSelectHost, keyPgUp(), visible)
	if m.cursor.Index != 0 {
		t.Fatalf("hostCursor = %d, want 0 after PgUp", m.cursor.Index)
	}
}

func TestHostFilterOwnsPrintableNavigationKeysAndPaste(t *testing.T) {
	hosts := []config.Host{{Name: "jump"}, {Name: "jump-kit"}, {Name: "another"}}
	picker := newHostPicker(hosts)
	for _, key := range []string{"/", "j", "u", "m", "p", "-", "k"} {
		picker.key(components.ScreenSelectHost, keyMsg(key), 2)
	}
	if picker.filter.Value() != "jump-k" || len(picker.matches) != 1 {
		t.Fatalf("filter=%q matches=%d", picker.filter.Value(), len(picker.matches))
	}
	picker.editFilter(tea.PasteMsg{Content: "it"})
	selected, _ := picker.key(components.ScreenSelectHost, keyEnter(), 2)
	if selected == nil || selected.Name != "jump-kit" || picker.filtering {
		t.Fatalf("selection: %+v", selected)
	}
	picker.key(components.ScreenSelectHost, keyMsg("/"), 2)
	picker.key(components.ScreenSelectHost, keyMsg("j"), 2)
	picker.key(components.ScreenSelectHost, keyDown(), 2)
	if picker.cursor.Index != 1 {
		t.Fatal("arrow keys should still move while filtering")
	}
	picker.key(components.ScreenSelectHost, keyEsc(), 2)
	if picker.filtering || len(picker.matches) != len(hosts) || picker.cursor != (components.Selection{}) {
		t.Fatal("Esc did not restore all hosts")
	}
}

func TestWizardManualHostHistoryAndApprovalSnapshot(t *testing.T) {
	saved := session.ForwardSpec{Type: session.Remote, Protocol: session.UDP, LocalAddr: "127.0.0.1:1024", RemoteAddr: "0.0.0.0:9080"}
	w := New(nil, func(name string, cfg session.SSHConfig) []session.ForwardSpec {
		if name != "example.com" || cfg.User != "test" || cfg.Port != "2222" {
			t.Fatalf("wrong profile %s", name)
		}
		return []session.ForwardSpec{saved}
	})
	result := w.Begin()
	w.Paste(result.Next, tea.PasteMsg{Content: "test@example.com:2222"})
	for _, want := range []components.Screen{components.ScreenSelectType, components.ScreenInputPort, components.ScreenInputPort, components.ScreenInputPort} {
		result = w.Key(result.Next, keyEnter(), 25)
		if result.Err != nil || result.Next != want || result.Submit != nil {
			t.Fatalf("unexpected transition: %+v", result)
		}
	}
	if w.form.pending == nil {
		t.Fatal("non-loopback UDP requires confirmation")
	}
	w.Paste(result.Next, tea.PasteMsg{Content: "1"})
	if w.form.input != saved.RemoteAddr {
		t.Fatal("paste changed a pending bind")
	}
	w.form.Spec.RemoteAddr = "0.0.0.0:9999"
	w.form.Host.Name = "different"
	result = w.Key(result.Next, keyEnter(), 25)
	if result.Submit == nil || result.Submit.Spec != saved || result.Submit.Host.Name != "example.com" || w.form.pending != nil {
		t.Fatalf("did not submit the original draft: %+v", result.Submit)
	}
}

func TestPickerLongLabelsStayInsideSelectionRows(t *testing.T) {
	name := strings.Repeat("very-long-name", 6)
	picker := newHostPicker([]config.Host{{Name: name, Labels: []string{strings.Repeat("label", 18), "extra"}}})
	for _, width := range []int{32, 53, 120} {
		body := picker.view(width, 20)
		if lipgloss.Width(body) > width || lipgloss.Height(body) != 5 || !strings.Contains(ansi.Strip(body), "label") {
			t.Fatalf("width=%d: %q", width, ansi.Strip(body))
		}
	}
}

func TestClearedFilterRestoresAllHostsWithoutHistory(t *testing.T) {
	w := New([]config.Host{{Name: "one"}, {Name: "two"}}, nil)
	step := w.Begin().Next
	w.Key(step, keyMsg("/"), 24)
	w.Key(step, keyMsg("z"), 24)
	if result := w.Key(step, keyEnter(), 24); result.Next != step {
		t.Fatal("empty filter result selected a host")
	}
	w.Key(step, tea.KeyPressMsg{Code: tea.KeyBackspace}, 24)
	if len(w.picker.matches) != 2 || w.picker.cursor.Index != 0 {
		t.Fatal("clearing query did not restore the list")
	}
	if got := w.Key(step, keyEnter(), 24); got.Next != components.ScreenSelectType || len(w.form.defaults) != 0 {
		t.Fatal("host selection requires a history provider")
	}
}

func TestManualHostValidationAndBack(t *testing.T) {
	for _, hosts := range [][]config.Host{nil, {{Name: "alias"}}} {
		w := New(hosts, nil)
		step := w.Begin().Next
		back := components.ScreenMain
		if len(hosts) > 0 {
			step = w.Key(step, keyMsg("m"), 24).Next
			back = components.ScreenSelectHost
		}
		w.Key(step, keyMsg("@"), 24)
		if got := w.Key(step, keyEnter(), 24); got.Err == nil || got.Next != components.ScreenInputHost || got.Submit != nil {
			t.Fatal("invalid manual host escaped validation")
		}
		if got := w.Key(step, keyEsc(), 24).Next; got != back {
			t.Fatalf("back = %v, want %v", got, back)
		}
	}
}

func TestRecentMappingsShowListenerFirst(t *testing.T) {
	defaults := []session.ForwardSpec{
		{Type: session.Local, LocalAddr: "127.0.0.1:80", RemoteAddr: "127.0.0.1:8080"},
		{Type: session.Remote, Protocol: session.UDP, LocalAddr: "[::1]:53", RemoteAddr: "127.0.0.1:5353"},
	}
	form := newTunnelForm(config.Host{Name: "alias"}, defaults, 30)
	wide := ansi.Strip(form.typeView(100, 30))
	for _, route := range []string{"127.0.0.1:80 -> 127.0.0.1:8080", "127.0.0.1:5353 -> [::1]:53"} {
		if !strings.Contains(wide, route) {
			t.Fatalf("missing recent route %q:\n%s", route, wide)
		}
	}
	if strings.Contains(form.typeView(40, 30), "Recent") {
		t.Fatal("recent endpoint obscured the mode on a narrow terminal")
	}
}

func TestRemoteUDPBindConfirmationPolicy(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:5353", "[::1]:5353"} {
		if remoteUDPBindRequiresConfirmation(addr) {
			t.Fatalf("loopback bind %q should not require exposure confirmation", addr)
		}
	}
	for _, addr := range []string{"0.0.0.0:5353", "192.0.2.10:5353", "bad-address"} {
		if !remoteUDPBindRequiresConfirmation(addr) {
			t.Fatalf("non-loopback bind %q should require exposure confirmation", addr)
		}
	}
}

package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
)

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

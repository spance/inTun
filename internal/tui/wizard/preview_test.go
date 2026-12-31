package wizard

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/theme"
)

func TestLivePreviewDoesNotCommitDraft(t *testing.T) {
	saved := session.ForwardSpec{Type: session.Remote, Protocol: session.UDP, LocalAddr: "53", RemoteAddr: "[::1]:5353"}
	form := tunnelForm{defaults: []session.ForwardSpec{saved}}
	form.beginInput(typeItem{t: saved.Type, p: saved.Protocol})
	form.input = "54"
	view := ansi.Strip(form.portView(100, 20))
	if !strings.Contains(view, "UDP REMOTE [::1]:5353 -> LOCAL 127.0.0.1:54") || form.Spec.LocalAddr != "" {
		t.Fatalf("edited first step: %s", view)
	}
	form.acceptInput()
	form.input = ""
	if spec := form.previewSpec(); spec.RemoteAddr != "" || spec.LocalAddr != "127.0.0.1:54" {
		t.Fatalf("cleared field: %+v", spec)
	}
	form.input = "[2001:db8:1234:5678::1]:65535"
	for _, width := range []int{32, 48, 80, 120} {
		view := ansi.Strip(form.portView(width, 8))
		if !strings.Contains(view, ":65535") || !strings.Contains(view, ":54") ||
			lipgloss.Width(view) > width || lipgloss.Height(view) > 5 || form.pending != nil {
			t.Fatalf("width %d: %q", width, view)
		}
	}
	form.beginInput(typeItem{t: session.Dynamic, p: session.TCP})
	form.input = "1080"
	if view := ansi.Strip(form.portView(80, 20)); !strings.Contains(view, "DYNAMIC 127.0.0.1:1080 -> SOCKS5") {
		t.Fatal(view)
	}
}

func TestHighlightPreservesUnicodeAndRepeatedMatches(t *testing.T) {
	for _, s := range []string{"Key机房KEY", "Key.key", "abc", "测试"} {
		got := highlight(s, "key", theme.SelectedStyle)
		if ansi.Strip(got) != s || lipgloss.Width(got) != lipgloss.Width(s) {
			t.Fatalf("%q changed to %q", s, got)
		}
	}
}

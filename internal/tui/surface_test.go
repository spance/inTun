package tui

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tui/tunnels"
	"github.com/spance/intun/internal/tunnel"
)

func TestTunnelColorHierarchy(t *testing.T) {
	item := tunnel.Snapshot{ID: 1, Name: "edge", Status: tunnel.StatusRunning, LatencyKnown: true,
		Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "[::1]:443"}}
	for rtt, tone := range map[int]color.Color{9: theme.ColorMuted, 180: theme.ColorWarning, 650: theme.ColorDanger} {
		item.Latency = time.Duration(rtt) * time.Millisecond
		list := tunnels.New(&listControlsStub{items: []tunnel.Snapshot{item}})
		lines := strings.Split(list.View(list.Frame(), 120, 16), "\n")
		assertCellColors(t, lines[2], "Running", theme.ColorPanel, theme.ColorSuccess)
		assertCellColors(t, lines[3], "RTT", tone, nil)
		assertCellColors(t, lines[3], "[::1]", theme.ColorMuted, nil)
		assertCellColors(t, lines[3], "443", theme.ColorSelected, nil)
		assertCellColors(t, lines[3], "REMOTE", theme.ColorRemote, nil)
	}
}

func assertCellColors(t *testing.T, line, needle string, fg, bg color.Color) {
	t.Helper()
	prefix, _, found := strings.Cut(stripANSI(line), needle)
	if !found {
		t.Fatalf("missing %q in %q", needle, stripANSI(line))
	}
	canvas := lipgloss.NewCanvas(lipgloss.Width(line), 1).Compose(lipgloss.NewLayer(line))
	cell := canvas.CellAt(lipgloss.Width(prefix), 0)
	same := func(a, b color.Color) bool {
		if a == nil || b == nil {
			return a == nil && b == nil
		}
		return color.RGBAModel.Convert(a) == color.RGBAModel.Convert(b)
	}
	if !same(cell.Style.Fg, fg) || !same(cell.Style.Bg, bg) {
		t.Fatalf("%q: fg/bg %v/%v, want %v/%v", needle, cell.Style.Fg, cell.Style.Bg, fg, bg)
	}
}

func styledLine(t *testing.T, view, needle string) string {
	t.Helper()
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(stripANSI(line), needle) {
			return line
		}
	}
	t.Fatalf("missing %q in:\n%s", needle, stripANSI(view))
	return ""
}

func TestModalColorsStayInsideBadges(t *testing.T) {
	for severity, tone := range map[components.ModalSeverity]color.Color{
		components.ModalInfo: theme.ColorAccent, components.ModalSuccess: theme.ColorSuccess,
		components.ModalWarning: theme.ColorWarning, components.ModalDanger: theme.ColorDanger,
	} {
		modal := components.RenderModalSpec(60, components.ModalSpec{
			Title: "Result", Severity: severity, Body: []string{"Summary"},
			Actions: []components.ModalAction{{Key: "Enter", Label: "OK"}},
		}).Fit(8, 0)
		title := styledLine(t, modal.Content, "Result")
		assertCellColors(t, title, "Result", theme.ColorPanel, tone)
		assertCellColors(t, title, "│", theme.ColorAccent, nil)
		actions := styledLine(t, modal.Content, "[Enter]")
		assertCellColors(t, actions, "[Enter]", theme.ColorAccent, theme.ColorPanelHi)
		assertCellColors(t, actions, "OK", theme.ColorText, nil)
	}
}

// Text fixtures discard ANSI resets. Read the final cells so that a hole
// between two correctly styled strings is a regression too.
func assertRowBackground(t *testing.T, line string, width int, allowed ...color.Color) {
	t.Helper()
	if lipgloss.Width(line) != width {
		t.Fatalf("row width = %d, want %d: %q", lipgloss.Width(line), width, stripANSI(line))
	}
	canvas := lipgloss.NewCanvas(width, 1).Compose(lipgloss.NewLayer(line))
cells:
	for x := range width {
		cell := canvas.CellAt(x, 0)
		if cell.Width == 0 {
			continue
		}
		for _, want := range allowed {
			if cell.Style.Bg != nil && color.RGBAModel.Convert(cell.Style.Bg) == color.RGBAModel.Convert(want) {
				continue cells
			}
		}
		t.Fatalf("wrong background at column %d: %v in %q", x, cell.Style.Bg, stripANSI(line))
	}
}

func TestWizardChoiceBackground(t *testing.T) {
	for _, width := range []int{32, 52, 121} {
		m := newTestModel(nil)
		defer m.Close()
		m.create = recentRemoteWizard()
		m.resize(width, 24)
		m = updateModel(m, keyMsg("c"))
		for _, choice := range []string{"edge.example.com", "Remote TCP", "Remote UDP"} {
			view := m.View().Content
			lines := strings.Split(view, "\n")
			clean := stripANSI(view)
			y := lineIndex(clean, "› "+choice)
			if y < 0 || y+1 >= len(lines) {
				t.Fatalf("selection missing: %s\n%s", choice, clean)
			}
			if choice == "edge.example.com" {
				assertRowBackground(t, lines[y], width, theme.ColorPanelHi, theme.ColorWarning)
			} else {
				assertRowBackground(t, lines[y], width, theme.ColorPanelHi)
			}
			assertRowBackground(t, lines[y+1], width, theme.ColorPanelHi)
			assertRowBackground(t, lines[len(lines)-1], width, theme.ColorSurface, theme.ColorPanelHi)
			if choice == "Remote TCP" && width >= 52 {
				for _, part := range []string{"Recent", ":1080 -> ", ":20112"} {
					if !strings.Contains(stripANSI(lines[y]), part) {
						t.Fatalf("missing %q in %s", part, stripANSI(lines[y]))
					}
				}
			}
			if choice == "edge.example.com" {
				m = updateModel(m, keyEnter())
			} else {
				m = updateModel(m, keyDown())
			}
		}
	}
}

func TestWizardSearchPreservesLabelAndFocus(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m.create = recentRemoteWizard()
	m.resize(80, 24)
	for _, key := range []string{"c", "/", "d", "G"} {
		m = updateModel(m, keyMsg(key))
	}
	view := m.View().Content
	y := lineIndex(stripANSI(view), "› edge.example.com")
	if y < 0 {
		t.Fatal(stripANSI(view))
	}
	line := strings.Split(view, "\n")[y]
	assertCellColors(t, line, "dg", theme.ColorAccent, theme.ColorPanelHi)
	assertCellColors(t, line, "lab", theme.ColorPanel, theme.ColorWarning)
	assertRowBackground(t, line, 80, theme.ColorPanelHi, theme.ColorWarning)
}

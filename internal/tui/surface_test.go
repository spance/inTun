package tui

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/theme"
)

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

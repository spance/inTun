package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestViewQuitConfirmOverlay(t *testing.T) {
	m := newTestModelWithTunnel()
	normal := stripANSI(m.View().Content)
	m.confirmQuit = true

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Confirm Exit") {
		t.Error("quit confirmation should show title")
	}
	if !strings.Contains(clean, "Active tunnels are still running") {
		t.Error("quit confirmation should explain active tunnels")
	}
	if !strings.Contains(clean, "Cancel") {
		t.Error("quit confirmation should show cancel action")
	}
	if lineIndex(clean, "Name") != lineIndex(normal, "Name") {
		t.Error("quit confirmation should overlay the main screen without pushing the table down")
	}
}

func TestRenderModalKeepsBorderAligned(t *testing.T) {
	body := strings.Join([]string{
		lipgloss.NewStyle().Background(lipgloss.Color("#D29922")).Render("Confirm Exit"),
		"",
		"Active tunnels are still running",
		"this line is intentionally much longer than the modal content width and should be clipped",
	}, "\n")

	clean := stripANSI(renderModal(80, body, 56).content)
	lines := strings.Split(clean, "\n")

	for _, line := range lines {
		if width := lipgloss.Width(line); width != 56 {
			t.Fatalf("modal line width = %d, want 56: %q", width, line)
		}
		if !strings.HasPrefix(line, "╭") && !strings.HasPrefix(line, "│") && !strings.HasPrefix(line, "╰") {
			t.Fatalf("modal line missing left border: %q", line)
		}
		if !strings.HasSuffix(line, "╮") && !strings.HasSuffix(line, "│") && !strings.HasSuffix(line, "╯") {
			t.Fatalf("modal line missing right border: %q", line)
		}
	}
}

func TestOverlayCentersModalAsSingleBlock(t *testing.T) {
	modal := renderModal(120, strings.Join([]string{
		lipgloss.NewStyle().Background(lipgloss.Color("#D29922")).Render("Confirm Exit"),
		"Active tunnels are still running",
		"[Enter/Y/Q] Exit    [Esc/N] Cancel",
	}, "\n"), 56)

	clean := stripANSI(overlayCentered(strings.Repeat("\n", 30), modal, 120, 30))
	positions := make([]int, 0)
	for _, line := range strings.Split(clean, "\n") {
		if idx := strings.IndexAny(line, "╭│╰"); idx >= 0 {
			positions = append(positions, idx)
		}
	}
	if len(positions) == 0 {
		t.Fatal("expected overlay border lines")
	}
	for _, pos := range positions {
		if pos != positions[0] {
			t.Fatalf("modal line starts are misaligned: %v", positions)
		}
	}
}

func TestOverlayMasksBaseOutsideModal(t *testing.T) {
	baseLines := make([]string, 12)
	for i := range baseLines {
		baseLines[i] = fmt.Sprintf("base-row-%02d", i)
	}
	base := strings.Join(baseLines, "\n")
	modal := renderModal(80, "Confirm Exit", 32)

	clean := stripANSI(overlayCentered(base, modal, 80, 12))
	lines := strings.Split(clean, "\n")
	if strings.Contains(clean, "base-row") {
		t.Fatalf("full-screen mask should hide base content:\n%s", clean)
	}
	if strings.TrimSpace(lines[0]) != "" {
		t.Fatalf("top mask row should be blank: %q", lines[0])
	}
	if strings.HasPrefix(strings.TrimLeft(lines[0], " "), "+") || strings.Contains(lines[0], "Confirm Exit") {
		t.Fatalf("modal should not be placed at top row: %q", lines[0])
	}
}

func TestOverlayMasksModalRows(t *testing.T) {
	baseLines := make([]string, 12)
	for i := range baseLines {
		baseLines[i] = "background-list-item-border"
	}
	base := strings.Join(baseLines, "\n")
	modal := renderModal(80, "Confirm Exit", 32)

	clean := stripANSI(overlayCentered(base, modal, 80, 12))
	for _, line := range strings.Split(clean, "\n") {
		if strings.Contains(line, "Confirm Exit") {
			if strings.Contains(line, "background-list-item-border") {
				t.Fatalf("modal row should mask background content: %q", line)
			}
			if strings.Contains(line, "...") {
				t.Fatalf("modal row should not contain truncation dots: %q", line)
			}
			return
		}
	}
	t.Fatal("expected modal content")
}

func lineIndex(s, needle string) int {
	for i, line := range strings.Split(s, "\n") {
		if strings.Contains(line, needle) {
			return i
		}
	}
	return -1
}

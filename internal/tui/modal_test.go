package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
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
	assertTunnelMasked(t, normal, clean)
}

func assertTunnelMasked(t *testing.T, page, dialog string) {
	t.Helper()
	if !strings.Contains(page, "test-tunnel") {
		t.Fatal("expected a visible tunnel before opening the dialog")
	}
	if strings.Contains(dialog, "test-tunnel") || strings.Contains(dialog, "Reconnect") {
		t.Fatal("tunnel details or commands visible behind the dialog")
	}
	if lipgloss.Width(dialog) != lipgloss.Width(page) || lipgloss.Height(dialog) != lipgloss.Height(page) {
		t.Fatal("dialog changed the terminal canvas size")
	}
}

func TestDialogsUseFocusedPanelBorder(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	quit := m.renderQuitConfirmModal(120)
	for _, modal := range []components.ModalView{quit, quit.Fit(8, 0), m.helpView(120)} {
		want, _, _ := strings.Cut(theme.Panel(modal.Width, 0, true).Render(""), "\n")
		got, _, _ := strings.Cut(modal.Content, "\n")
		if got != want {
			t.Fatalf("dialog and focused panel borders differ: %q vs %q", got, want)
		}
	}
}

func TestHelpStartsWithFullBuildVersion(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	for _, tc := range []struct {
		screen  components.Screen
		version string
	}{
		{components.ScreenMain, "v1.2.0-52-g8d7901b-dirty"},
		{components.ScreenSelectHost, "v2.0.0-rc.1"},
		{components.ScreenSelectType, ""},
		{components.ScreenSFTP, "v2.0.0-rc.1-123-g" + strings.Repeat("a", 40) + "-dirty"},
	} {
		m.screen, m.version = tc.screen, tc.version
		m.resize(100, 30)
		m = updateModel(m, keyMsg("?"))
		view := checkedPage(t, m)
		var content []string
		for _, line := range strings.Split(view, "\n") {
			line = strings.TrimSpace(line)
			if text := strings.Trim(line, " │─"); strings.HasPrefix(line, "│") && text != "" {
				content = append(content, strings.Join(strings.Fields(text), " "))
			}
		}
		heading := "Shortcut Keys " + m.screenName()
		if m.version != "" {
			heading = m.version + "\n" + heading
		}
		if !strings.HasPrefix(strings.Join(content, "\n"), heading+"\n") {
			t.Fatalf("%s: unexpected first lines in help:\n%s", m.screenName(), view)
		}
		m = updateModel(m, keyEsc())
	}
}

func TestRenderModalKeepsBorderAligned(t *testing.T) {
	body := []string{
		lipgloss.NewStyle().Background(lipgloss.Color("#D29922")).Render("Confirm Exit"),
		"",
		"Active tunnels are still running",
		"this line is intentionally much longer than the modal content width and should be clipped",
	}

	clean := stripANSI(components.MeasureModal(80, 24, 56, 0).Render(body).Content)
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
	modal := components.MeasureModal(120, 30, 56, 0).Render([]string{
		lipgloss.NewStyle().Background(lipgloss.Color("#D29922")).Render("Confirm Exit"),
		"Active tunnels are still running",
		"[Enter/Y/Q] Exit    [Esc/N] Cancel",
	})

	clean := stripANSI(components.OverlayCentered(strings.Repeat("\n", 30), modal, 120, 30))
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
	modal := components.MeasureModal(80, 12, 32, 0).Render([]string{"Confirm Exit"})

	clean := stripANSI(components.OverlayCentered(base, modal, 80, 12))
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
	modal := components.MeasureModal(80, 12, 32, 0).Render([]string{"Confirm Exit"})

	clean := stripANSI(components.OverlayCentered(base, modal, 80, 12))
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

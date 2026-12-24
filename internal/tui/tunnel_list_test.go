package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func TestVisibleTunnelRowsBoundedByTerminalHeight(t *testing.T) {
	const count = 10000
	for _, selected := range []int{0, 1, 5000, count - 1} {
		calls := 0
		rows := visibleTunnelRows(count, selected, 23, func(i int) string {
			calls++
			return fmt.Sprintf("#%d\nroute\nflow\nerror\nend", i)
		})
		if calls != 4 || lipgloss.Height(rows) != 23 || !strings.Contains(rows, fmt.Sprintf("#%d\n", selected)) {
			t.Errorf("selected %d rendered %d rows: %q", selected, calls, rows)
		}
	}
}

func TestTunnelListKeepsVariableHeightSelectionInView(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	frame := tunnelFrame{items: make([]tunnel.Snapshot, 100)}
	for i := range frame.items {
		item := tunnel.Snapshot{ID: i + 1, Name: fmt.Sprintf("node-%03d", i), Status: tunnel.StatusRunning}
		if i%2 == 0 {
			item.Status = tunnel.StatusError
			item.Error = "relay not installed"
			item.Failure = &session.Failure{Code: session.FailureUDPRelay}
		}
		frame.items[i] = item
	}
	for _, width := range []int{40, 120} {
		m.width = width
		for _, height := range []int{5, 8, 11, 18, 27} {
			for _, selected := range []int{0, 1, 50, 51, 98, 99} {
				frame.selected = selected
				content := strings.TrimSuffix(m.renderMainScreen(frame, height), "\n")
				clean := stripANSI(content)
				if !strings.Contains(clean, frame.items[selected].Name) || lipgloss.Height(content) > height || lipgloss.Width(content) > width {
					t.Fatalf("selection %d in %dx%d:\n%s", selected, width, height, clean)
				}
				if height >= 8 && selected%2 == 0 && !strings.Contains(clean, "Install a compatible") {
					t.Fatalf("selected diagnostic clipped: %dx%d\n%s", width, height, clean)
				}
			}
		}
	}
}

func TestTunnelShortcutsUseFrameEvenWhenStatusChanges(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	frame := m.tunnelFrame()
	if err := m.manager.Stop(frame.items[0].ID); err != nil {
		t.Fatal(err)
	}
	before := stripANSI(m.renderShortcuts(frame))
	after := stripANSI(m.renderShortcuts(m.tunnelFrame()))
	if !strings.Contains(before, "Stop") || !strings.Contains(after, "Start") {
		t.Fatalf("before=%q after=%q", before, after)
	}
}

func TestLoadingSpinnerStopsWhenDrawerIsHidden(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	if cmd := m.filePage().tick(m.filePageVisible()); cmd != nil {
		t.Fatal("idle spinner scheduled")
	}
	m.screen = ScreenSFTP
	m.files.operation.active = true
	start := m.filePage().tick(m.filePageVisible())
	if start == nil || m.filePage().tick(m.filePageVisible()) != nil {
		t.Fatal("spinner was not scheduled exactly once")
	}
	updated, next := m.Update(start())
	if next == nil {
		t.Fatal("loading spinner did not animate")
	}
	m = updated.(Model)
	m.files.operation.active = false
	updated, next = m.Update(m.files.spinner.Tick())
	if next != nil || updated.(Model).files.spinning {
		t.Fatal("hidden spinner kept scheduling frames")
	}
}

func TestTrafficFlowUsesOnlyVisibleHistory(t *testing.T) {
	history := make([]int64, 21)
	history[0] = 1 << 40
	history[18], history[19], history[20] = 32*1024, 48*1024, 64*1024
	got := stripANSI(renderTrafficFlow(history, 20))
	if want := strings.Repeat("·", 17) + "▄▆█"; got != want {
		t.Fatalf("flow=%q, want %q", got, want)
	}
}

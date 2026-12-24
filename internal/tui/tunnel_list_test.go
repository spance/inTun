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
	list := newTunnelList(nil)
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
		for _, height := range []int{5, 8, 11, 18, 27} {
			for _, selected := range []int{0, 1, 50, 51, 98, 99} {
				frame.selected = selected
				content := strings.TrimSuffix(list.view(frame, width, height), "\n")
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
	frame := m.list.frame()
	if err := m.manager.Stop(frame.items[0].ID); err != nil {
		t.Fatal(err)
	}
	before := stripANSI(m.renderShortcuts(frame))
	after := stripANSI(m.renderShortcuts(m.list.frame()))
	if !strings.Contains(before, "Stop") || !strings.Contains(after, "Start") {
		t.Fatalf("before=%q after=%q", before, after)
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

type listControlsStub struct {
	items  []tunnel.Snapshot
	action string
	id     int
	err    error
}

func (s *listControlsStub) List() []tunnel.Snapshot { return s.items }
func (s *listControlsStub) Stop(id int) error       { s.action, s.id = "stop", id; return s.err }
func (s *listControlsStub) Delete(id int) error     { s.action, s.id = "delete", id; return s.err }
func (s *listControlsStub) Restart(id int) error    { s.action, s.id = "restart", id; return s.err }

func TestTunnelListActionsTargetSnapshotID(t *testing.T) {
	for _, tc := range []struct {
		status      tunnel.Status
		key, action string
	}{
		{tunnel.StatusConnecting, "s", "stop"},
		{tunnel.StatusRunning, "s", "stop"},
		{tunnel.StatusStopped, "s", "restart"},
		{tunnel.StatusError, "r", "restart"},
		{tunnel.StatusError, "y", "restart"},
		{tunnel.StatusStopped, "d", "delete"},
	} {
		target := tunnel.Snapshot{ID: 93, Status: tc.status}
		if tc.key == "y" {
			target.Failure = &session.Failure{Code: session.FailureHostKeyNotCached}
		}
		controls := &listControlsStub{items: []tunnel.Snapshot{{ID: 7}, target}}
		list := newTunnelList(controls)
		list.key("j")
		result := list.key(tc.key)
		if !result.handled || result.notice != "" || result.open != nil || controls.action != tc.action || controls.id != target.ID {
			t.Errorf("key=%q status=%s got %s(%d) result=%+v", tc.key, tc.status, controls.action, controls.id, result)
		}
	}
}

func TestTunnelListCommitsOnlySuccessfulDelete(t *testing.T) {
	controls := &listControlsStub{items: []tunnel.Snapshot{{ID: 41}, {ID: 72, Status: tunnel.StatusRunning, UploadSpeed: 32}}}
	list := newTunnelList(controls)
	list.sample()
	list.key("down")
	if result := list.key("f"); result.open == nil || result.open.ID != 72 {
		t.Fatal("SFTP did not get the selected snapshot")
	}
	controls.err = fmt.Errorf("delete failed")
	if result := list.key("d"); result.notice != "delete failed" || list.selected != 1 || len(list.history[72]) != 1 {
		t.Fatal("failed delete discarded the selection or history")
	}
	controls.err = nil
	if result := list.key("d"); result.notice != "" || list.selected != 0 || len(list.history[72]) != 0 || len(list.history[41]) != 1 {
		t.Fatal("delete should select previous row and discard only the deleted history")
	}
}

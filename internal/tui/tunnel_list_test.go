package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func TestSampleTunnelTrafficCapsHistoryAndDropsStaleIDs(t *testing.T) {
	conn := testutil.NewMockConnection()
	exec := testutil.NewMockExecutor()
	exec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return conn, nil
	}
	m := testModelWith(nil, tunnel.Dependencies{Executor: exec})
	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, err := m.manager.Create("flow", cfg, session.Local, "8080", "80")
	if err != nil {
		t.Fatal(err)
	}
	m.list.history = map[int][]int64{999: []int64{1, 2, 3}}

	var total int64
	start := time.Now()
	for i := int64(0); i < 125; i++ {
		total += i
		conn.SetStats(total, total)
		m.manager.Sample(start.Add(time.Duration(i) * time.Second))
		m.list.sample()
	}

	if _, ok := m.list.history[999]; ok {
		t.Fatal("traffic history should drop stale tunnel IDs")
	}
	history := m.list.history[tun.ID()]
	if len(history) != 120 {
		t.Fatalf("history length = %d, want 120", len(history))
	}
	if got := history[len(history)-1]; got != 248 {
		t.Fatalf("last traffic sample = %d, want 248", got)
	}
}

func TestRenderTrafficFlowUsesFixedWidthAndNoLabel(t *testing.T) {
	rendered := stripANSI(renderTrafficFlow([]int64{0, 1024, 64 * 1024, 1024 * 1024}, 12))
	if strings.Contains(rendered, "FLOW") {
		t.Fatalf("traffic flow should not include a label: %q", rendered)
	}
	if got := len([]rune(rendered)); got != 20 {
		t.Fatalf("rendered flow width = %d, want minimum 20: %q", got, rendered)
	}
}

func TestViewSelectedTunnel(t *testing.T) {
	m := newTestModelWithTunnel()
	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create("second-tunnel", cfg, session.Local, "9090", "90")

	m.list.selected = 1
	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "second-tunnel") {
		t.Error("Selected tunnel should be visible")
	}
}

func TestViewLatencyDisplay(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetPing(45 * time.Millisecond)
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)
	m.manager.Sample(time.Now())
	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "45ms") {
		t.Error("View should show latency when available")
	}
}

func TestViewStoppedTunnel(t *testing.T) {
	m := newTestModelWithTunnel()
	if err := m.manager.Stop(m.manager.List()[0].ID); err != nil {
		t.Fatal(err)
	}

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Stopped") {
		t.Error("View should show 'Stopped' status")
	}
}

func TestRenderTunnelSummaryFitsWidth(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetStats(1024, 2048)
	conn.SetPing(50 * time.Millisecond)
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)
	m.manager.Sample(time.Now())

	clean := stripANSI(m.list.frame().summary(80))
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > 80 {
			t.Fatalf("summary line width = %d, want <= 80: %q", got, line)
		}
	}
}

func TestRenderTunnelFlowLineSuspendsWhenNotRunning(t *testing.T) {
	tun := tunnel.Snapshot{Status: tunnel.StatusError, Error: "failed"}
	clean := stripANSI(renderTunnelFlowLine(tun, []int64{1, 2, 3}, 40))
	if !strings.Contains(clean, "flow paused") {
		t.Fatalf("error tunnel should show paused flow state: %q", clean)
	}
	if strings.Contains(clean, "▁") || strings.Contains(clean, "·") {
		t.Fatalf("error tunnel should not render a live flow graph: %q", clean)
	}
}

func TestViewConnectingTunnel(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetRunning(false)
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Connecting") {
		t.Error("View should show 'Connecting' status")
	}
}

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
		list.move("j", 120, 20)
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
	list.move("down", 120, 20)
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

package tunnels

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func keyMsg(s string) tea.KeyMsg { return tea.KeyPressMsg(tea.Key{Text: s, Code: []rune(s)[0]}) }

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

func TestSampleTunnelTrafficCapsHistoryAndDropsStaleIDs(t *testing.T) {
	conn := testutil.NewMockConnection()
	exec := testutil.NewMockExecutor()
	exec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return conn, nil
	}
	manager := tunnel.NewManager(tunnel.Dependencies{Executor: exec})
	defer manager.StopAll()
	list := New(manager)
	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, err := manager.Create(tunnel.CreateRequest{Name: "flow", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"}})
	if err != nil {
		t.Fatal(err)
	}
	list.history = map[int][]int64{999: []int64{1, 2, 3}}

	var total int64
	start := time.Now()
	for i := int64(0); i < 125; i++ {
		total += i
		conn.SetStats(total, total)
		manager.Sample(start.Add(time.Duration(i) * time.Second))
		list.Sample()
	}

	if _, ok := list.history[999]; ok {
		t.Fatal("traffic history should drop stale tunnel IDs")
	}
	history := list.history[tun.ID()]
	if len(history) != 120 {
		t.Fatalf("history length = %d, want 120", len(history))
	}
	if got := history[len(history)-1]; got != 248 {
		t.Fatalf("last traffic sample = %d, want 248", got)
	}
}

func TestRenderTrafficFlowUsesFixedWidthAndNoLabel(t *testing.T) {
	rendered := ansi.Strip(renderTrafficFlow([]int64{0, 1024, 64 * 1024, 1024 * 1024}, 12))
	if strings.Contains(rendered, "FLOW") {
		t.Fatalf("traffic flow should not include a label: %q", rendered)
	}
	if got := len([]rune(rendered)); got != 20 {
		t.Fatalf("rendered flow width = %d, want minimum 20: %q", got, rendered)
	}
}

func TestSummaryKeepsTrafficPairAsWidthGrows(t *testing.T) {
	frame := Frame{items: make([]tunnel.Snapshot, 103)}
	for i := range frame.items {
		frame.items[i].Status = tunnel.StatusRunning
	}
	frame.items[0].Status = tunnel.StatusError
	frame.items[0].UploadBytes, frame.items[0].DownloadBytes = 128<<20, 4<<20
	seenTotals := false
	for width := 32; width <= 100; width++ {
		line := ansi.Strip(frame.Summary(width))
		if lipgloss.Width(line) != width || strings.Contains(line, "\n") {
			t.Fatalf("summary does not fill a single row at %d: %q", width, line)
		}
		for _, want := range []string{"ALL 103", "RUN 102", "ERR 1"} {
			if !strings.Contains(line, want) {
				t.Fatalf("missing %q at %d: %q", want, width, line)
			}
		}
		tx, rx := strings.Contains(line, "TX 128.00 MB"), strings.Contains(line, "RX 4.00 MB")
		if tx != rx || (seenTotals || width >= 80) && !tx {
			t.Fatalf("traffic pair lost at %d: %q", width, line)
		}
		seenTotals = tx
	}
}

func TestRenderTunnelFlowLineSuspendsWhenNotRunning(t *testing.T) {
	tun := tunnel.Snapshot{Status: tunnel.StatusError, Error: "failed"}
	clean := ansi.Strip(renderTunnelFlowLine(tun, []int64{1, 2, 3}, 40))
	if !strings.Contains(clean, "flow paused") {
		t.Fatalf("error tunnel should show paused flow state: %q", clean)
	}
	if strings.Contains(clean, "▁") || strings.Contains(clean, "·") {
		t.Fatalf("error tunnel should not render a live flow graph: %q", clean)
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
	list := New(nil)
	frame := Frame{items: make([]tunnel.Snapshot, 100)}
	for i := range frame.items {
		item := tunnel.Snapshot{ID: i + 1, Name: fmt.Sprintf("node-%03d", i), Status: tunnel.StatusRunning}
		if i%2 == 0 {
			item.Status = tunnel.StatusError
			item.Error = "relay not installed"
			item.Failure = &session.Failure{Code: session.FailureUDPRelay}
		}
		frame.items[i] = item
	}
	for _, width := range []int{32, 40, 120} {
		for _, height := range []int{2, 3, 4, 5, 8, 11, 18, 27} {
			for _, selected := range []int{0, 1, 50, 51, 98, 99} {
				frame.selected = selected
				content := strings.TrimSuffix(list.View(frame, width, height), "\n")
				clean := ansi.Strip(content)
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

func TestTrafficFlowUsesOnlyVisibleHistory(t *testing.T) {
	history := make([]int64, 21)
	history[0] = 1 << 40
	history[18], history[19], history[20] = 32*1024, 48*1024, 64*1024
	got := ansi.Strip(renderTrafficFlow(history, 20))
	if want := strings.Repeat("·", 17) + "▅▇█"; got != want {
		t.Fatalf("flow=%q, want %q", got, want)
	}
}

func TestFlowSeparatesIdleFromMissingAndScalesSmallBursts(t *testing.T) {
	line := ansi.Strip(renderTrafficFlow([]int64{-1, 0, 100, 400, 1600}, 240))
	if want := strings.Repeat(" ", 232) + "··▂▂▄▄██"; line != want {
		t.Fatalf("wide flow = %q", line)
	}
	if got := ansi.Strip(renderTrafficFlow(nil, 80)); strings.TrimSpace(got) != "" {
		t.Fatalf("invented samples: %q", got)
	}
}

func TestConnectingProgressUsesStableCells(t *testing.T) {
	first, second := connectingLine(2*time.Second), connectingLine(2500*time.Millisecond)
	if first == second || lipgloss.Width(first) != lipgloss.Width(second) || !strings.Contains(ansi.Strip(second), "2s elapsed") {
		t.Fatalf("connecting indicator: %q then %q", first, second)
	}
}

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
		list := New(controls)
		list.Move("j", 120, 20)
		result := list.Key(keyMsg(tc.key))
		if !result.Handled || result.Notice != "" || result.Open != nil || controls.action != tc.action || controls.id != target.ID {
			t.Errorf("key=%q status=%s got %s(%d) result=%+v", tc.key, tc.status, controls.action, controls.id, result)
		}
	}
}

func TestTunnelListCommitsOnlySuccessfulDelete(t *testing.T) {
	controls := &listControlsStub{items: []tunnel.Snapshot{{ID: 41}, {ID: 72, Status: tunnel.StatusRunning, UploadSpeed: 32}}}
	list := New(controls)
	list.Sample()
	list.Move("down", 120, 20)
	if result := list.Key(keyMsg("f")); result.Open == nil || result.Open.ID != 72 {
		t.Fatal("SFTP did not get the selected snapshot")
	}
	controls.err = fmt.Errorf("delete failed")
	if result := list.Key(keyMsg("d")); result.Notice != "delete failed" || list.selected != 1 || len(list.history[72]) != 1 {
		t.Fatal("failed delete discarded the selection or history")
	}
	controls.err = nil
	if result := list.Key(keyMsg("d")); result.Notice != "" || list.selected != 0 || len(list.history[72]) != 0 || len(list.history[41]) != 1 {
		t.Fatal("delete should select previous row and discard only the deleted history")
	}
}

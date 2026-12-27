package tui

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func TestViewSelectedTunnel(t *testing.T) {
	m := newTestModelWithTunnel()
	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create(tunnel.CreateRequest{Name: "second-tunnel", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "9090", RemoteAddr: "90"}})

	m.list.Select(1)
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

	clean := stripANSI(m.list.Frame().Summary(80))
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > 80 {
			t.Fatalf("summary line width = %d, want <= 80: %q", got, line)
		}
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

func TestTunnelShortcutsUseFrameEvenWhenStatusChanges(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	frame := m.list.Frame()
	current, _ := frame.Current()
	if err := m.manager.Stop(current.ID); err != nil {
		t.Fatal(err)
	}
	before := stripANSI(m.renderShortcuts(frame))
	after := stripANSI(m.renderShortcuts(m.list.Frame()))
	if !strings.Contains(before, "Stop") || !strings.Contains(after, "Start") {
		t.Fatalf("before=%q after=%q", before, after)
	}
}

type listControlsStub struct {
	reads  int
	items  []tunnel.Snapshot
	action string
	id     int
	err    error
}

func (s *listControlsStub) List() []tunnel.Snapshot { s.reads++; return s.items }
func (s *listControlsStub) Stop(id int) error       { s.action, s.id = "stop", id; return s.err }
func (s *listControlsStub) Delete(id int) error     { s.action, s.id = "delete", id; return s.err }
func (s *listControlsStub) Restart(id int) error    { s.action, s.id = "restart", id; return s.err }

package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func TestModelNavigateTunnels(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create("tunnel1", cfg, session.Local, "8080", "80")
	m.manager.Create("tunnel2", cfg, session.Local, "9090", "90")
	m.manager.Create("tunnel3", cfg, session.Local, "7070", "70")

	m.list.selected = 1

	m = updateModel(m, keyUp())
	if m.list.selected != 0 {
		t.Errorf("after up, selectedIndex = %d, want 0", m.list.selected)
	}

	m = updateModel(m, keyDown())
	if m.list.selected != 1 {
		t.Errorf("after down, selectedIndex = %d, want 1", m.list.selected)
	}

	m = updateModel(m, keyDown())
	if m.list.selected != 2 {
		t.Errorf("after down again, selectedIndex = %d, want 2", m.list.selected)
	}
}

func TestModelStopStartTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.manager.Create("test-tunnel", cfg, session.Local, "8080", "80")
	m.list.selected = 0

	m = updateModel(m, keyMsg("s"))
	if tun.Snapshot().Status != tunnel.StatusStopped {
		t.Errorf("after 's', tunnel status = %v, want %v", tun.Snapshot().Status, tunnel.StatusStopped)
	}

	m.manager.Restart(tun.ID())
	m = updateModel(m, keyMsg("s"))
	if tun.Snapshot().Status != tunnel.StatusStopped {
		t.Errorf("'s' on running tunnel should stop it")
	}
}

func TestModelDeleteTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create("t1", cfg, session.Local, "8080", "80")
	m.manager.Create("t2", cfg, session.Local, "9090", "90")
	m.list.selected = 1

	m = updateModel(m, keyMsg("d"))

	tunnels := m.manager.List()
	if len(tunnels) != 1 {
		t.Errorf("after delete, tunnels count = %d, want 1", len(tunnels))
	}
}

func TestConnectingTunnelCanBeStopped(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetRunning(false)
	m := newTestModelWithTunnelSpec("connecting", session.ForwardSpec{
		Type:       session.Local,
		Protocol:   session.TCP,
		LocalAddr:  "8080",
		RemoteAddr: "80",
	}, conn)

	shortcuts := stripANSI(m.renderShortcuts(m.list.frame()))
	if !strings.Contains(shortcuts, "Connecting") || !strings.Contains(shortcuts, "Stop") {
		t.Fatalf("connecting shortcuts should expose cancellation: %q", shortcuts)
	}
	m = updateModel(m, keyMsg("s"))
	snapshot := m.manager.List()[0]
	if snapshot.Status != tunnel.StatusStopped || conn.IsRunning() {
		t.Fatalf("stop connecting result = status:%v running:%v", snapshot.Status, conn.IsRunning())
	}
}

func TestControlCRequestsExitFromSFTPScreen(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if !m.confirmQuit {
		t.Fatal("Ctrl+C in SFTP should open the exit confirmation")
	}
}

func TestRenderShortcutsDoesNotLeaveTrailingSeparator(t *testing.T) {
	m := newTestModelWithTunnel()
	m.width = 120
	m.screen = ScreenSFTP

	clean := strings.TrimSpace(stripANSI(m.renderShortcuts(m.list.frame())))
	if strings.HasSuffix(clean, "·") {
		t.Fatalf("shortcut bar should not leave a trailing separator: %q", clean)
	}
}

func TestRenderMainShortcutsFollowSelectedTunnelState(t *testing.T) {
	m := newTestModelWithTunnel()
	m.width = 120

	running := stripANSI(m.renderShortcuts(m.list.frame()))
	if !strings.Contains(running, "SFTP") || !strings.Contains(running, "Stop") {
		t.Fatalf("running tunnel shortcuts should prioritize SFTP and Stop: %q", running)
	}

	errorConn := testutil.NewMockConnection()
	errorConn.SetFailure(session.FailureSSHConnection, "refused")
	m = newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, errorConn)
	errored := stripANSI(m.renderShortcuts(m.list.frame()))
	if !strings.Contains(errored, "Reconnect") {
		t.Fatalf("error tunnel shortcuts should prioritize reconnect: %q", errored)
	}
	if strings.Contains(errored, "SFTP") || strings.Contains(errored, "Stop") {
		t.Fatalf("error tunnel shortcuts should hide running-only actions: %q", errored)
	}

	if err := m.manager.Stop(m.manager.List()[0].ID); err != nil {
		t.Fatal(err)
	}
	stopped := stripANSI(m.renderShortcuts(m.list.frame()))
	if !strings.Contains(stopped, "Start") {
		t.Fatalf("stopped tunnel shortcuts should show Start: %q", stopped)
	}
}

func TestQuitConfirmWithRunningTunnel(t *testing.T) {
	m := newTestModelWithTunnel()
	output := m.View().Content
	clean := stripANSI(output)
	if strings.Contains(clean, "Active tunnels are still running") {
		t.Error("Should not show quit confirmation before pressing q")
	}

	m.confirmQuit = true
	output = m.View().Content
	clean = stripANSI(output)
	if !strings.Contains(clean, "Active tunnels are still running") {
		t.Error("Should show quit confirmation when confirmQuit is true")
	}
}

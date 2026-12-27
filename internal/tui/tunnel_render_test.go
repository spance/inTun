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

func TestViewTunnelList(t *testing.T) {
	m := newTestModelWithTunnel()
	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "test-tunnel") {
		t.Error("View output should contain tunnel name")
	}
	if !strings.Contains(clean, "LOCAL") {
		t.Error("View output should contain tunnel type")
	}
	if !strings.Contains(clean, ":8080") {
		t.Error("View output should contain local port")
	}
	if !strings.Contains(clean, ":80") {
		t.Error("View output should contain remote port")
	}
}

func TestViewDoesNotPrefixHostPortAddressWithExtraColon(t *testing.T) {
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP,
		LocalAddr: "127.0.0.1:5555", RemoteAddr: "192.0.2.15:5551",
	}, testutil.NewMockConnection())

	output := m.View().Content
	clean := stripANSI(output)

	if strings.Contains(clean, ":127.0.0.1:5555") {
		t.Error("local address should not get an extra leading colon")
	}
	if strings.Contains(clean, ":192.0.2.15:5551") {
		t.Error("remote address should not get an extra leading colon")
	}
	if !strings.Contains(clean, "127.0.0.1:5555") {
		t.Error("local host:port address should remain visible")
	}
	if !strings.Contains(clean, "192.0.2.15:5551") {
		t.Error("remote host:port address should remain visible")
	}
}

func TestViewTableFitsMinimumWidth(t *testing.T) {
	m := newTestModelWithTunnelSpec("very-long-production-tunnel-name-that-needs-truncation", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP,
		LocalAddr: "127.0.0.1:555555555555", RemoteAddr: "192.0.2.15:555155555555",
	}, testutil.NewMockConnection())
	m.width = 80
	m.height = 20

	output := m.View().Content
	clean := stripANSI(output)

	for _, line := range strings.Split(clean, "\n") {
		if width := lipgloss.Width(line); width > 80 {
			t.Fatalf("line width = %d, want <= 80: %q", width, line)
		}
	}
}

func TestViewTunnelStatus(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetStats(1024, 2048)
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)
	m.manager.Sample(time.Now())
	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Running") {
		t.Error("View should show Running status")
	}
	if !strings.Contains(clean, "1.00 KB") {
		t.Error("View should show traffic stats")
	}
}

func TestViewErrorState(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetFailure(session.FailureSSHConnection, "connection refused")
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Error") {
		t.Error("View should show Error status")
	}
	if !strings.Contains(clean, "connection refused") {
		t.Error("View should show error message")
	}
}

func TestViewHostKeyError(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetFailure(session.FailureHostKeyNotCached, "unknown host")
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Host key not cached") {
		t.Error("View should show host key hint")
	}
}

func TestViewAuthError(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetFailure(session.FailureSSHAuth, "no valid key")
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Authentication failed") {
		t.Error("View should show auth error message")
	}
	if !strings.Contains(clean, "~/.ssh/id_rsa") {
		t.Error("View should show key path hint")
	}
}

func TestViewConnectionLostShowsDetail(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetFailure(session.FailureSSHConnectionLost, "EOF")
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80",
	}, conn)

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "SSH connection lost") {
		t.Error("View should show connection lost message")
	}
	if !strings.Contains(clean, "EOF") {
		t.Error("View should show connection lost detail")
	}
}

func TestViewRendersLocalUDPRouteAndRelayHint(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetFailure(session.FailureUDPRelay, "executable file not found")
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type:       session.Local,
		Protocol:   session.UDP,
		LocalAddr:  "127.0.0.1:5353",
		RemoteAddr: "127.0.0.1:53",
	}, conn)
	m.width = 160
	m.height = 24

	clean := stripANSI(m.View().Content)
	if !strings.Contains(clean, "UDP LOCAL") || !strings.Contains(clean, "127.0.0.1:5353 -> REMOTE 127.0.0.1:53") {
		t.Fatalf("UDP route is not clear in view:\n%s", clean)
	}
	if !strings.Contains(clean, "compatible intun binary") {
		t.Fatalf("missing remote relay installation hint:\n%s", clean)
	}
	for _, line := range strings.Split(clean, "\n") {
		if width := lipgloss.Width(line); width > 160 {
			t.Fatalf("UDP error view line width = %d, want <= 160: %q", width, line)
		}
	}
	m.width = 80
	for _, line := range strings.Split(stripANSI(m.View().Content), "\n") {
		if width := lipgloss.Width(line); width > 80 {
			t.Fatalf("compact UDP view line width = %d, want <= 80: %q", width, line)
		}
	}
}

func TestViewRendersRemoteUDPDirection(t *testing.T) {
	m := newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type:       session.Remote,
		Protocol:   session.UDP,
		LocalAddr:  "127.0.0.1:53",
		RemoteAddr: "0.0.0.0:5353",
	}, testutil.NewMockConnection())
	m.width = 160
	m.height = 20

	clean := stripANSI(m.View().Content)
	if !strings.Contains(clean, "UDP REMOTE") || !strings.Contains(clean, "0.0.0.0:5353 -> LOCAL 127.0.0.1:53") {
		t.Fatalf("Remote UDP direction is not clear in view:\n%s", clean)
	}
}

func TestViewDynamicTunnel(t *testing.T) {
	m := newTestModelWithTunnel()
	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create(tunnel.CreateRequest{Name: "socks-proxy", Profile: cfg, Forward: session.ForwardSpec{Type: session.Dynamic, LocalAddr: "1080", RemoteAddr: ""}})

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "SOCKS5") {
		t.Error("Dynamic tunnel should show 'SOCKS5' for remote")
	}
}

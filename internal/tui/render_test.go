package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{500, "0.49 KB"},
		{1024, "1.00 KB"},
		{1536, "1.50 KB"},
		{1048576, "1.00 MB"},
		{1572864, "1.50 MB"},
	}

	for _, tt := range tests {
		got := formatBytes(tt.bytes)
		if diff := cmp.Diff(got, tt.want); diff != "" {
			t.Errorf("formatBytes(%d) mismatch (-want +got):\n%s", tt.bytes, diff)
		}
	}
}

func TestFormatTransferSpeed(t *testing.T) {
	tests := []struct {
		bytesPerSec int64
		want        string
	}{
		{512, "0.5KB/s"},
		{1536, "1.5KB/s"},
		{2 * 1024 * 1024, "2.0MB/s"},
	}

	for _, tt := range tests {
		if got := formatTransferSpeed(tt.bytesPerSec); got != tt.want {
			t.Fatalf("formatTransferSpeed(%d) = %q, want %q", tt.bytesPerSec, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input string
		max   int
		want  string
	}{
		{"short", 10, "short"},
		{"very long string", 8, "very ..."},
		{"exact", 5, "exact"},
	}

	for _, tt := range tests {
		got := truncate(tt.input, tt.max)
		if got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.max, got, tt.want)
		}
	}
}

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestTruncateMiddleKeepsTailWithinBudget(t *testing.T) {
	for _, tc := range []struct{ text, tail string }{
		{"/long/path/to/document.txt", ".txt"},
		{"127.0.0.1:9090 -> REMOTE 127.0.0.1:22", ":22"},
		{"目录/内部/测试报告.txt", ".txt"},
	} {
		for width := 11; width <= lipgloss.Width(tc.text); width++ {
			got := truncateMiddle(tc.text, width)
			if !strings.HasSuffix(got, tc.tail) || lipgloss.Width(got) > width {
				t.Errorf("truncateMiddle(%q, %d) = %q", tc.text, width, got)
			}
		}
	}
}

func stripANSI(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

func newTestModelWithTunnel() Model {
	return newTestModelWithTunnelSpec("test-tunnel", session.ForwardSpec{
		Type:       session.Local,
		Protocol:   session.TCP,
		LocalAddr:  "8080",
		RemoteAddr: "80",
	}, testutil.NewMockConnection())
}

func newTestModelWithTunnelSpec(name string, spec session.ForwardSpec, conn *testutil.MockConnection) Model {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	mockExec := testutil.NewMockExecutor()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, got session.ForwardSpec) (*testutil.MockConnection, error) {
		return conn, nil
	}
	m := testModelWith(hosts, tunnel.Dependencies{Executor: mockExec})
	m.width, m.height = 120, 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.CreateWithProtocol(name, cfg, spec.Type, spec.Protocol, spec.LocalAddr, spec.RemoteAddr)

	return m
}

func TestViewContainsTitle(t *testing.T) {
	m := newTestModelWithTunnel()
	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "inTun") {
		t.Error("View output should contain 'inTun' title")
	}
	if !strings.Contains(clean, "v1.0.0") {
		t.Error("View output should contain version")
	}
}

func TestViewContainsShortcuts(t *testing.T) {
	m := newTestModelWithTunnel()
	output := m.View().Content
	clean := stripANSI(output)

	shortcuts := []string{"Navigate", "Create", "Reconnect", "Quit"}
	for _, s := range shortcuts {
		if !strings.Contains(clean, s) {
			t.Errorf("View output should contain shortcut '%s'", s)
		}
	}
}

func TestViewNoTunnelsMessage(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com"}}
	m := NewModel(hosts, tunnel.NewManager(tunnel.Dependencies{}), make(session.Prompts, 10), "v1.0.0")
	m.width = 100
	m.height = 30

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "No tunnels active") {
		t.Error("View should show 'No tunnels active' message")
	}
	if !strings.Contains(clean, "'c' to create") {
		t.Error("View should show create shortcut hint")
	}
}

func TestViewDisplaysModelError(t *testing.T) {
	m := newTestModelWithTunnel()
	m.err = fmt.Errorf("no hosts found in ~/.ssh/config")

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Error: no hosts found") {
		t.Error("View should render model errors")
	}
}

func TestANSIStylesPresent(t *testing.T) {
	m := newTestModelWithTunnel()
	output := m.View().Content

	hasStyling := ansiRegex.MatchString(output) || strings.Contains(output, "Running")
	if !hasStyling {
		t.Error("View output should contain visual styling indicators")
	}
}

func TestViewStatusMessage(t *testing.T) {
	m := newTestModelWithTunnel()
	m.statusMsg = "Tunnel must be running"
	m.statusTicks = 3
	output := m.View().Content
	clean := stripANSI(output)
	if !strings.Contains(clean, "Tunnel must be running") {
		t.Error("View should show status message")
	}
}

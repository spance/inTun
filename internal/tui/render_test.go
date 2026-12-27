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
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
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
		got := components.FormatBytes(tt.bytes)
		if diff := cmp.Diff(got, tt.want); diff != "" {
			t.Errorf("components.FormatBytes(%d) mismatch (-want +got):\n%s", tt.bytes, diff)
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
		if got := components.FormatTransferSpeed(tt.bytesPerSec); got != tt.want {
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
		got := components.Truncate(tt.input, tt.max)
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
			got := components.TruncateMiddle(tc.text, width)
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
	m.manager.Create(tunnel.CreateRequest{Name: name, Profile: cfg, Forward: spec})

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

func TestTopBarAnchorsModeAfterTitleAndVersion(t *testing.T) {
	for _, mode := range []string{"TUNNELS", "SFTP", "HOSTS", "CONNECT", "TYPES", "PORT"} {
		for _, width := range []int{32, 47, 48, 64, 80, 164} {
			title := "inTun  user@" + strings.Repeat("服务器", 10) + ":2222"
			bar := stripANSI(renderTopBar(width, title, mode, "v2.0.0-rc.1"))
			if lipgloss.Width(bar) != width || !strings.HasSuffix(bar, "── "+mode+" ") {
				t.Fatalf("mode not anchored at %d: %q", width, bar)
			}
			if width >= 48 && !strings.Contains(bar, " v2.0.0-rc.1 ─") {
				t.Fatalf("missing version tag before divider: %q", bar)
			}
		}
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

	title := theme.TitleStyle.Render("inTun  Interactive SSH Tunnel")
	if !ansiRegex.MatchString(title) || !strings.HasPrefix(output, title) {
		t.Error("title must carry the configured ANSI style")
	}
}

func TestViewStatusMessage(t *testing.T) {
	m := newTestModelWithTunnel()
	m.notice.Message = "Tunnel must be running"
	m.statusTicks = 3
	output := m.View().Content
	clean := stripANSI(output)
	if !strings.Contains(clean, "Tunnel must be running") {
		t.Error("View should show status message")
	}
}

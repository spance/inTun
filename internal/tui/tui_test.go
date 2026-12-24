package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func keyMsg(s string) tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Text: s, Code: []rune(s)[0]})
}

func keyEnter() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})
}

func keyEsc() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc})
}

func keyTab() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyTab})
}

func keyDown() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyDown})
}

func keyUp() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyUp})
}

func keyBackspace() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace})
}

func keyPgDown() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyPgDown})
}

func keyPgUp() tea.KeyMsg {
	return tea.KeyPressMsg(tea.Key{Code: tea.KeyPgUp})
}

func updateModel(m Model, msg tea.Msg) Model {
	result, _ := m.Update(msg)
	return result.(Model)
}

func runCommandChain(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for cmd != nil {
		msg := cmd()
		result, next := m.Update(msg)
		m = result.(Model)
		cmd = next
	}
	return m
}

func newTestModel(hosts []config.Host) Model {
	return testModelWith(hosts, tunnel.Dependencies{})
}

func testModelWith(hosts []config.Host, deps tunnel.Dependencies) Model {
	if deps.Executor == nil {
		deps.Executor = testutil.NewMockExecutor()
	}
	return NewModel(hosts, tunnel.NewManager(deps), make(session.Prompts, 10), "v1.0.0-test")
}

func TestModelInit(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)

	cmd := m.Init()
	if cmd == nil {
		t.Error("Init should return a command")
	}
}

func TestModelScreenTransition(t *testing.T) {
	hosts := []config.Host{
		{Name: "host1", Hostname: "host1.example.com", User: "user1", Port: "22"},
		{Name: "host2", Hostname: "host2.example.com", User: "user2", Port: "22"},
	}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	if m.screen != ScreenMain {
		t.Errorf("initial screen = %v, want %v", m.screen, ScreenMain)
	}

	m = updateModel(m, keyMsg("c"))
	if m.screen != ScreenSelectHost {
		t.Errorf("after 'c' key, screen = %v, want %v", m.screen, ScreenSelectHost)
	}

	m = updateModel(m, keyEnter())
	if m.screen != ScreenSelectType {
		t.Errorf("after Enter in host select, screen = %v, want %v", m.screen, ScreenSelectType)
	}

	m = updateModel(m, keyEnter())
	if m.screen != ScreenInputPort {
		t.Errorf("after Enter in type select, screen = %v, want %v", m.screen, ScreenInputPort)
	}
}

func TestModelBackNavigation(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	if m.screen != ScreenSelectHost {
		t.Errorf("'c' should go to ScreenSelectHost, got %v", m.screen)
	}

	m = updateModel(m, keyEsc())
	if m.screen != ScreenMain {
		t.Errorf("Esc from host select should return to main screen, got %v", m.screen)
	}

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	if m.screen != ScreenSelectType {
		t.Errorf("Enter from host select should go to ScreenSelectType, got %v", m.screen)
	}

	m = updateModel(m, keyEsc())
	if m.screen != ScreenSelectHost {
		t.Errorf("Esc from type select should return to host select, got %v", m.screen)
	}

	m = updateModel(m, keyEnter())
	if m.screen != ScreenSelectType {
		t.Errorf("Enter should go to ScreenSelectType again, got %v", m.screen)
	}

	m = updateModel(m, keyEnter())
	if m.screen != ScreenInputPort {
		t.Errorf("Enter from type select should go to ScreenInputPort, got %v", m.screen)
	}

	m = updateModel(m, keyEsc())
	if m.screen != ScreenSelectType {
		t.Errorf("Esc from port input should return to type select, got %v", m.screen)
	}
}

func TestHostSelectScrollsLongList(t *testing.T) {
	hosts := make([]config.Host, 40)
	for i := range hosts {
		hosts[i] = config.Host{
			Name:     fmt.Sprintf("host-%02d", i),
			Hostname: fmt.Sprintf("host-%02d.example.com", i),
			User:     "user",
			Port:     "22",
		}
	}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 20
	m.screen = ScreenSelectHost

	visible := hostSelectVisibleItems(m.height)
	if visible >= len(hosts) {
		t.Fatalf("visible items = %d, want fewer than host count", visible)
	}

	m = updateModel(m, keyPgDown())
	if m.create.picker.cursor.index != visible {
		t.Fatalf("hostCursor = %d, want %d after PgDown", m.create.picker.cursor.index, visible)
	}
	if m.create.picker.cursor.offset == 0 {
		t.Fatal("hostScroll should move after PgDown")
	}

	clean := stripANSI(m.create.picker.view(m.width, m.height))
	if !strings.Contains(clean, fmt.Sprintf("%d-", m.create.picker.cursor.offset+1)) {
		t.Fatalf("host list should render scroll range, got:\n%s", clean)
	}

	m = updateModel(m, keyPgUp())
	if m.create.picker.cursor.index != 0 {
		t.Fatalf("hostCursor = %d, want 0 after PgUp", m.create.picker.cursor.index)
	}
}

func TestModelPortInput(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())

	m = updateModel(m, keyMsg("8"))
	m = updateModel(m, keyMsg("0"))
	m = updateModel(m, keyMsg("8"))
	m = updateModel(m, keyMsg("0"))

	if m.create.form.input != "8080" {
		t.Errorf("portInput = %q, want %q", m.create.form.input, "8080")
	}

	m = updateModel(m, keyBackspace())
	if m.create.form.input != "808" {
		t.Errorf("after backspace, portInput = %q, want %q", m.create.form.input, "808")
	}
}

func TestModelPortInputPasteAddress(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())

	m = updateModel(m, keyMsg("127.0.0.1:5555"))
	if m.create.form.input != "127.0.0.1:5555" {
		t.Fatalf("local listen paste portInput = %q, want %q", m.create.form.input, "127.0.0.1:5555")
	}

	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("192.0.2.15:5551"))
	if m.create.form.input != "192.0.2.15:5551" {
		t.Fatalf("remote target paste portInput = %q, want %q", m.create.form.input, "192.0.2.15:5551")
	}
}

func TestModelDynamicPortInputPasteFiltersAddress(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())

	for i := 0; i < 4; i++ {
		m = updateModel(m, keyDown())
	}
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("127.0.0.1:1080"))

	if m.create.form.input != "1270011080" {
		t.Fatalf("dynamic paste portInput = %q, want only digits", m.create.form.input)
	}
}

func TestModelRejectsEmptyPortInput(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())

	if m.screen != ScreenInputPort {
		t.Errorf("screen = %v, want ScreenInputPort", m.screen)
	}
	if m.err == nil {
		t.Fatal("empty port input should set an error")
	}
	if got := len(m.manager.List()); got != 0 {
		t.Fatalf("tunnel count = %d, want 0", got)
	}
}

func TestModelDynamicTunnelPortInput(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())

	for i := 0; i < 4; i++ {
		m = updateModel(m, keyDown())
	}

	m = updateModel(m, keyEnter())
	if m.create.form.spec.Type != session.Dynamic {
		t.Errorf("selectedType = %v, want %v", m.create.form.spec.Type, session.Dynamic)
	}

	m = updateModel(m, keyMsg("1"))
	m = updateModel(m, keyMsg("0"))
	m = updateModel(m, keyMsg("8"))
	m = updateModel(m, keyMsg("0"))

	if m.create.form.input != "1080" {
		t.Errorf("portInput = %q, want %q", m.create.form.input, "1080")
	}
}

func TestModelCreatesLocalUDPTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyDown())
	m = updateModel(m, keyEnter())
	if m.create.form.spec.Type != session.Local || m.create.form.spec.Protocol != session.UDP {
		t.Fatalf("selection = %s/%s, want Local/UDP", m.create.form.spec.Type, m.create.form.spec.Protocol)
	}
	m = updateModel(m, keyMsg("5353"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("53"))
	m = updateModel(m, keyEnter())

	tunnels := m.manager.List()
	if len(tunnels) != 1 {
		t.Fatalf("tunnel count = %d, want 1", len(tunnels))
	}
	if tunnels[0].Forward.Protocol != session.UDP || tunnels[0].Forward.LocalAddr != "127.0.0.1:5353" || tunnels[0].Forward.RemoteAddr != "127.0.0.1:53" {
		t.Fatalf("UDP tunnel = %#v", tunnels[0])
	}
}

func TestModelCreatesRemoteUDPTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	for i := 0; i < 3; i++ {
		m = updateModel(m, keyDown())
	}
	m = updateModel(m, keyEnter())
	if m.create.form.spec.Type != session.Remote || m.create.form.spec.Protocol != session.UDP {
		t.Fatalf("selection = %s/%s, want Remote/UDP", m.create.form.spec.Type, m.create.form.spec.Protocol)
	}
	m = updateModel(m, keyMsg("53"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("5353"))
	m = updateModel(m, keyEnter())

	tunnels := m.manager.List()
	if len(tunnels) != 1 {
		t.Fatalf("tunnel count = %d, want 1", len(tunnels))
	}
	forward := tunnels[0].Forward
	if forward.Type != session.Remote || forward.Protocol != session.UDP || forward.LocalAddr != "127.0.0.1:53" || forward.RemoteAddr != "127.0.0.1:5353" {
		t.Fatalf("Remote UDP forward = %#v", forward)
	}
}

func TestModelConfirmsNonLoopbackRemoteUDPBind(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	for i := 0; i < 3; i++ {
		m = updateModel(m, keyDown())
	}
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("53"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("0.0.0.0:5353"))
	m = updateModel(m, keyEnter())

	if m.create.form.pending == nil {
		t.Fatal("non-loopback Remote UDP bind should require confirmation")
	}
	if len(m.manager.List()) != 0 {
		t.Fatal("Remote UDP tunnel should not be created before confirmation")
	}
	clean := stripANSI(m.View().Content)
	if !strings.Contains(clean, "Expose Remote UDP Port?") || !strings.Contains(clean, "0.0.0.0:5353") || !strings.Contains(clean, "127.0.0.1:53") {
		t.Fatalf("confirmation modal does not show operation direction and endpoints:\n%s", clean)
	}
	m = updateModel(m, keyMsg("y"))
	if m.create.form.pending != nil || m.screen != ScreenMain || len(m.manager.List()) != 1 {
		t.Fatalf("confirmed Remote UDP creation state = pending:%v screen:%v tunnels:%d", m.create.form.pending != nil, m.screen, len(m.manager.List()))
	}
}

func TestRemoteUDPBindConfirmationPolicy(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:5353", "[::1]:5353"} {
		if remoteUDPBindRequiresConfirmation(addr) {
			t.Fatalf("loopback bind %q should not require exposure confirmation", addr)
		}
	}
	for _, addr := range []string{"0.0.0.0:5353", "192.0.2.10:5353", "bad-address"} {
		if !remoteUDPBindRequiresConfirmation(addr) {
			t.Fatalf("non-loopback bind %q should require exposure confirmation", addr)
		}
	}
}

func TestModelQuit(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)

	_, cmd := m.Update(keyMsg("q"))
	if cmd == nil {
		t.Error("'q' key should trigger quit command")
	}
}

func TestModelQuitConfirmsWithLiveTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create("live-tunnel", cfg, session.Local, "8080", "80")

	result, cmd := m.Update(keyMsg("q"))
	m = result.(Model)
	if cmd != nil {
		t.Fatal("'q' with a live tunnel should open confirmation instead of quitting immediately")
	}
	if !m.confirmQuit {
		t.Fatal("confirmQuit should be true with a live tunnel")
	}

	result, cmd = m.Update(keyEsc())
	m = result.(Model)
	if cmd != nil {
		t.Fatal("Esc should cancel quit confirmation, not quit")
	}
	if m.confirmQuit {
		t.Fatal("confirmQuit should be false after Esc")
	}

	result, _ = m.Update(keyMsg("q"))
	m = result.(Model)
	if !m.confirmQuit {
		t.Fatal("confirmQuit should reopen on q")
	}

	_, cmd = m.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("second q should confirm quit")
	}
}

func TestModelQuitDoesNotConfirmStoppedTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.manager.Create("stopped-tunnel", cfg, session.Local, "8080", "80")
	m.manager.Stop(tun.ID())

	_, cmd := m.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("'q' with only stopped tunnels should quit immediately")
	}
}

func TestModelNavigateTunnels(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	m.manager.Create("tunnel1", cfg, session.Local, "8080", "80")
	m.manager.Create("tunnel2", cfg, session.Local, "9090", "90")
	m.manager.Create("tunnel3", cfg, session.Local, "7070", "70")

	m.selectedIndex = 1

	m = updateModel(m, keyUp())
	if m.selectedIndex != 0 {
		t.Errorf("after up, selectedIndex = %d, want 0", m.selectedIndex)
	}

	m = updateModel(m, keyDown())
	if m.selectedIndex != 1 {
		t.Errorf("after down, selectedIndex = %d, want 1", m.selectedIndex)
	}

	m = updateModel(m, keyDown())
	if m.selectedIndex != 2 {
		t.Errorf("after down again, selectedIndex = %d, want 2", m.selectedIndex)
	}
}

func TestModelStopStartTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.manager.Create("test-tunnel", cfg, session.Local, "8080", "80")
	m.selectedIndex = 0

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
	m.selectedIndex = 1

	m = updateModel(m, keyMsg("d"))

	tunnels := m.manager.List()
	if len(tunnels) != 1 {
		t.Errorf("after delete, tunnels count = %d, want 1", len(tunnels))
	}
}

func TestModelNoHostsOpensManualConnection(t *testing.T) {
	m := newTestModel([]config.Host{})
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	if m.err != nil || m.screen != ScreenInputHost || !m.create.picker.manual.Focused() {
		t.Fatalf("'c' with no hosts should open manual input, screen=%v err=%v focused=%v", m.screen, m.err, m.create.picker.manual.Focused())
	}
}

func TestWindowSizeMsg(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)

	wsMsg := tea.WindowSizeMsg{Width: 80, Height: 24}
	m = updateModel(m, wsMsg)

	if m.width != 80 {
		t.Errorf("width = %d, want 80", m.width)
	}
	if m.height != 24 {
		t.Errorf("height = %d, want 24", m.height)
	}
}

func TestPromptModeHostKey(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	respChan := make(chan session.AuthResponse, 1)
	req := session.AuthRequest{
		Type:        session.AuthRequestHostKey,
		Host:        "test@example.com",
		Fingerprint: "SHA256:test",
		Response:    respChan,
	}

	authMsg := authRequestMsg{request: req}
	m = updateModel(m, authMsg)

	if m.auth.current == nil {
		t.Error("auth request should activate the prompt")
	}

	m = updateModel(m, keyMsg("a"))

	select {
	case resp := <-respChan:
		if !resp.Accept {
			t.Error("'a' key should accept host key")
		}
	default:
		t.Error("response should be sent")
	}
}

func TestPromptModePassword(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	respChan := make(chan session.AuthResponse, 1)
	req := session.AuthRequest{
		Type:       session.AuthRequestPassword,
		Host:       "user@example.com",
		RetryCount: 0,
		Response:   respChan,
	}

	authMsg := authRequestMsg{request: req}
	m = updateModel(m, authMsg)

	m = updateModel(m, keyMsg("t"))
	m = updateModel(m, keyMsg("e"))
	m = updateModel(m, keyMsg("s"))
	m = updateModel(m, keyMsg("t"))

	if m.auth.input != "test" {
		t.Errorf("promptInput = %q, want %q", m.auth.input, "test")
	}

	m = updateModel(m, keyEnter())

	select {
	case resp := <-respChan:
		if !resp.Accept {
			t.Error("Enter should submit password")
		}
		if resp.Password != "test" {
			t.Errorf("Password = %q, want %q", resp.Password, "test")
		}
	default:
		t.Error("response should be sent")
	}
}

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

func TestSelectedHostProfile(t *testing.T) {
	m := newTestModel(nil)
	m.create.form.host = config.Host{
		Hostname:     "example.com",
		Port:         "2222",
		User:         "alice",
		IdentityFile: "~/.ssh/custom",
	}

	cfg := m.create.form.host.SSHConfig()
	if cfg.Host != "example.com" || cfg.Port != "2222" || cfg.User != "alice" || cfg.IdentityFile != "~/.ssh/custom" {
		t.Fatalf("buildSSHConfig = %#v", cfg)
	}
}

func TestSFTPTransferErrorSetsStatus(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.screen = ScreenSFTP
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 100)

	m = updateModel(m, sftpTransferResult{err: fmt.Errorf("permission denied")})

	if m.files.transfer.active {
		t.Fatal("transfer should be marked complete after result")
	}
	if m.statusMsg == "" || !strings.Contains(m.statusMsg, "permission denied") {
		t.Fatalf("statusMsg = %q, want transfer error", m.statusMsg)
	}
	if !m.statusConfirm {
		t.Fatal("transfer result notice should wait for user confirmation")
	}
	if !strings.Contains(m.statusMsg, "FROM:") || !strings.Contains(m.statusMsg, "TO:") {
		t.Fatalf("statusMsg = %q, want source and target context", m.statusMsg)
	}
	if m.files.transfer.progress.Snapshot().Active {
		t.Fatal("progress should be inactive after result")
	}
}

func TestStatusConfirmWaitsForUserOK(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.setStatusConfirm("SFTP upload complete")

	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})

	if m.statusMsg == "" || !m.statusConfirm {
		t.Fatalf("confirmed status should not auto-dismiss, msg=%q confirm=%v", m.statusMsg, m.statusConfirm)
	}

	m = updateModel(m, keyEnter())
	if m.statusMsg != "" || m.statusConfirm {
		t.Fatalf("Enter should clear confirmed status, msg=%q confirm=%v", m.statusMsg, m.statusConfirm)
	}
}

func TestAutoStatusStillExpires(t *testing.T) {
	m := newTestModel(nil)
	m.setStatusMsg("short notice")

	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})

	if m.statusMsg != "" || m.statusConfirm {
		t.Fatalf("auto status should expire, msg=%q confirm=%v", m.statusMsg, m.statusConfirm)
	}
}

func TestStaleSFTPTransferResultIsIgnored(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.screen = ScreenSFTP
	m.files.transfer.id = 2
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 100)

	m = updateModel(m, sftpTransferResult{id: 1, err: fmt.Errorf("old failure")})

	if !m.files.transfer.active {
		t.Fatal("stale transfer result should not stop the current transfer")
	}
	if m.statusMsg != "" {
		t.Fatalf("stale transfer result set statusMsg = %q", m.statusMsg)
	}
}

func TestFormatSFTPTransferMessages(t *testing.T) {
	result := sftpTransferResult{
		err:     fmt.Errorf("copy: %w", context.Canceled),
		request: sftp.SyncRequest{Direction: sftp.SyncUpload, Source: "/local/file.txt", Target: "/remote/file.txt"},
	}
	if got := formatTransferResult(result); got != "SFTP upload cancelled" {
		t.Fatalf("cancel message = %q", got)
	}

	result.err = nil
	got := formatTransferResult(result)
	if !strings.Contains(got, "SFTP upload complete") || !strings.Contains(got, "FROM: /local/file.txt") || !strings.Contains(got, "TO: /remote/file.txt") {
		t.Fatalf("success message = %q", got)
	}

	result.report = sftp.TransferReport{
		SkippedCount: 2,
		Skipped: []sftp.SkippedItem{
			{Path: "/remote/link", Reason: "symbolic link"},
			{Path: "/remote/private", Reason: "permission denied"},
		},
	}
	got = formatTransferResult(result)
	if !strings.Contains(got, "finished with skips: 0 file(s) copied") || !strings.Contains(got, "Skipped 2 item(s)") || !strings.Contains(got, "/remote/link: symbolic link") {
		t.Fatalf("success message should include skipped summary: %q", got)
	}
}

func TestValidateSingleSyncSourceRejectsLocalSymlink(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "target.txt")
	if err := os.WriteFile(target, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(tmpDir, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	m := newTestModel(nil)
	m.files.panels[local].dir = tmpDir
	m.files.client = newSyncClient(t)
	m.screen = ScreenSFTP
	cmd := m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: link, Target: "remote/link.txt"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.statusMsg, "symbolic link") {
		t.Fatalf("statusMsg = %q, want symbolic link skip reason", m.statusMsg)
	}
}

func TestSFTPKeyFlowSwitchesFocusAndMovesOnlyActivePanel(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.panels[local].files = []sftp.FileEntry{{Name: "local.txt"}}
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "remote.txt"}}
	m.files.focus = 0

	m = updateModel(m, keyTab())
	if m.files.focus != 1 {
		t.Fatalf("Tab should switch focus to remote panel, got %d", m.files.focus)
	}

	m = updateModel(m, keyDown())
	if m.files.panels[remote].cursor.index != 1 {
		t.Fatalf("remote cursor = %d, want 1", m.files.panels[remote].cursor.index)
	}
	if m.files.panels[local].cursor.index != 0 {
		t.Fatalf("local cursor should not move while remote is focused, got %d", m.files.panels[local].cursor.index)
	}
}

func TestSFTPEnterDirNavigatesLocalDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	childDir := filepath.Join(tmpDir, "child")
	if err := os.Mkdir(childDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(childDir, "inside.txt"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "child", IsDir: true}}
	m.files.panels[local].cursor.index = 1

	cmd := m.filePage().enterDir()
	m = runCommandChain(t, m, cmd)

	if m.files.panels[local].dir != childDir {
		t.Fatalf("sftpLocalDir = %q, want %q", m.files.panels[local].dir, childDir)
	}
	if len(m.files.panels[local].files) != 1 || m.files.panels[local].files[0].Name != "inside.txt" {
		t.Fatalf("local files = %#v, want inside.txt", m.files.panels[local].files)
	}
	if m.files.panels[local].cursor.index != 0 || m.files.panels[local].cursor.offset != 0 {
		t.Fatalf("cursor/scroll = %d/%d, want reset", m.files.panels[local].cursor.index, m.files.panels[local].cursor.offset)
	}
}

func TestSFTPEnterDirRejectsFileSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt"}}
	m.files.panels[local].cursor.index = 1

	m.filePage().enterDir()

	if !strings.Contains(m.statusMsg, "preview") {
		t.Fatalf("statusMsg = %q, want preview hint", m.statusMsg)
	}
}

func TestSFTPNavigateToCancelledContext(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m.cancelCtx = ctx

	cmd := m.filePage().navigate(m.files.focus, t.TempDir())
	m = runCommandChain(t, m, cmd)

	if !strings.Contains(m.statusMsg, "cancelled") {
		t.Fatalf("statusMsg = %q, want cancelled", m.statusMsg)
	}
}

func TestSFTPKeyFlowBlocksActionsDuringTransfer(t *testing.T) {
	tests := []struct {
		key       tea.KeyMsg
		fieldName string
	}{
		{key: keyMsg("s"), fieldName: "sync"},
		{key: keyMsg("r"), fieldName: "sync-dir"},
		{key: keyMsg("v"), fieldName: "preview"},
		{key: keyMsg("n"), fieldName: "rename"},
	}

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			m := newTestModel(nil)
			m.screen = ScreenSFTP
			m.files.transfer.active = true
			m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt", Size: 1}}
			m.files.panels[local].cursor.index = 1

			m = updateModel(m, tt.key)

			if !strings.Contains(m.statusMsg, "Wait for transfer") {
				t.Fatalf("statusMsg = %q, want transfer guard", m.statusMsg)
			}
			if m.files.drawer.kind == renameDrawer {
				t.Fatal("rename mode should not start during transfer")
			}
			if m.files.drawer.kind == previewDrawer {
				t.Fatal("preview should not open during transfer")
			}
		})
	}
}

func TestSFTPRenameInputEditsAndEscCancels(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "old"

	m = updateModel(m, keyMsg("x"))
	if m.files.drawer.text != "oldx" {
		t.Fatalf("rename input = %q, want oldx", m.files.drawer.text)
	}

	m = updateModel(m, keyBackspace())
	if m.files.drawer.text != "old" {
		t.Fatalf("rename input after backspace = %q, want old", m.files.drawer.text)
	}

	m = updateModel(m, keyEsc())
	if (m.files.drawer.kind == renameDrawer) || m.files.drawer.text != "" {
		t.Fatalf("Esc should cancel rename input, renaming=%v input=%q", (m.files.drawer.kind == renameDrawer), m.files.drawer.text)
	}
}

func TestSFTPStartSyncRejectsDirectoryBeforeClientUse(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].cursor.index = 1
	m.files.panels[local].files = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	m = updateModel(m, keyMsg("s"))

	if !strings.Contains(m.statusMsg, "Use [r] for directory sync") {
		t.Fatalf("statusMsg = %q, want directory sync hint", m.statusMsg)
	}
	if m.files.transfer.active {
		t.Fatal("directory selected with file sync should not start transfer")
	}
}

func TestSFTPStartSyncRejectsRemoteDirectoryBeforeClientUse(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 1
	m.files.panels[remote].cursor.index = 1
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	cmd := m.filePage().startSync(false)

	if cmd != nil {
		t.Fatal("directory selected with remote file sync should not return a command")
	}
	if !strings.Contains(m.statusMsg, "Use [r] for directory sync") {
		t.Fatalf("statusMsg = %q, want directory sync hint", m.statusMsg)
	}
	if m.files.transfer.active {
		t.Fatal("remote directory selected with file sync should not start transfer")
	}
}

func TestSFTPExecuteRejectsEmptyPlan(t *testing.T) {
	m := newTestModel(nil)

	cmd := m.filePage().executeSync(sftp.SyncPlan{})

	if cmd != nil {
		t.Fatal("empty pending sync should not return a command")
	}
	if m.files.transfer.active {
		t.Fatal("empty pending sync should not enter transferring state")
	}
	if !strings.Contains(m.statusMsg, "No file selected") {
		t.Fatalf("statusMsg = %q, want no file selected", m.statusMsg)
	}
}

func TestValidateSingleSyncSourceRejectsLocalDirectoryAndMissing(t *testing.T) {
	tmpDir := t.TempDir()
	childDir := filepath.Join(tmpDir, "child")
	if err := os.Mkdir(childDir, 0755); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.files.client = newSyncClient(t)
	m.screen = ScreenSFTP
	cmd := m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: filepath.Join(tmpDir, "missing"), Target: "remote/missing"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.statusMsg, "source no longer exists") {
		t.Fatalf("missing source status=%q, want rejection", m.statusMsg)
	}

	cmd = m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: childDir, Target: "remote/child"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.statusMsg, "skipped non-regular file: directory") {
		t.Fatalf("directory source status=%q, want non-regular rejection", m.statusMsg)
	}
}

func TestSFTPRecursiveConfirmRejectsInvalidSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0

	cmd := m.filePage().startSync(true)
	if cmd != nil {
		t.Fatal("missing recursive selection should not return a command")
	}
	if !strings.Contains(m.statusMsg, "No file selected") {
		t.Fatalf("statusMsg = %q, want no file selected", m.statusMsg)
	}

	m.statusMsg = ""
	m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt"}}
	m.files.panels[local].cursor.index = 1
	cmd = m.filePage().startSync(true)
	if cmd != nil {
		t.Fatal("file recursive sync should not return a command")
	}
	if !strings.Contains(m.statusMsg, "Use [s] for file sync") {
		t.Fatalf("statusMsg = %q, want file sync hint", m.statusMsg)
	}
}

func TestRenderSFTPPreviewTruncatesAndCapsLines(t *testing.T) {
	m := newTestModel(nil)
	m.files.drawer.text = "abcdefghijklmnopqrstuvwxyz\nline-2\nline-3"

	rendered := stripANSI(m.filePage().renderSFTPPreview(10, 2))
	if !strings.Contains(rendered, "Preview") {
		t.Fatalf("preview render missing title:\n%s", rendered)
	}
	if strings.Contains(rendered, "line-3") {
		t.Fatalf("preview should cap rendered lines:\n%s", rendered)
	}
	if strings.Contains(rendered, "abcdefghijklmnopqrstuvwxyz") {
		t.Fatalf("preview should truncate long lines:\n%s", rendered)
	}
}

func TestSFTPPreviewLocalTextAndBinary(t *testing.T) {
	tmpDir := t.TempDir()
	textFile := filepath.Join(tmpDir, "text.txt")
	if err := os.WriteFile(textFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	binaryFile := filepath.Join(tmpDir, "binary.bin")
	if err := os.WriteFile(binaryFile, []byte{'a', 0, 'b'}, 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "text.txt"}, {Name: "binary.bin"}}
	m.files.panels[local].cursor.index = 1

	cmd := m.filePage().previewFile()
	m = runCommandChain(t, m, cmd)
	if !(m.files.drawer.kind == previewDrawer) || m.files.drawer.text != "hello" {
		t.Fatalf("text preview = %q previewing=%v, want hello true", m.files.drawer.text, (m.files.drawer.kind == previewDrawer))
	}

	m.files.panels[local].cursor.index = 2
	cmd = m.filePage().previewFile()
	m = runCommandChain(t, m, cmd)
	if m.files.drawer.text != "[binary file]" {
		t.Fatalf("binary preview = %q, want binary marker", m.files.drawer.text)
	}
}

func TestSFTPPreviewRejectsDirectoryAndMissingSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].files = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	m.filePage().previewFile()
	if !strings.Contains(m.statusMsg, "No file selected") {
		t.Fatalf("statusMsg = %q, want no selection", m.statusMsg)
	}

	m.statusMsg = ""
	m.files.panels[local].cursor.index = 1
	m.filePage().previewFile()
	if !strings.Contains(m.statusMsg, "Cannot preview a directory") {
		t.Fatalf("statusMsg = %q, want directory rejection", m.statusMsg)
	}
}

func TestSFTPConfirmRenameLocalSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, "old.txt")
	if err := os.WriteFile(oldPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "old.txt"}}
	m.files.panels[local].cursor.index = 1
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "new.txt"

	cmd := m.filePage().confirmRename()
	m = runCommandChain(t, m, cmd)

	if _, err := os.Stat(filepath.Join(tmpDir, "new.txt")); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}
	if (m.files.drawer.kind == renameDrawer) || m.files.drawer.text != "" {
		t.Fatalf("rename state not cleared: renaming=%v input=%q", (m.files.drawer.kind == renameDrawer), m.files.drawer.text)
	}
}

func TestSFTPContextAndPreviewHeightFallbacks(t *testing.T) {
	m := Model{}
	if m.filePage().ctx == nil {
		t.Fatal("sftpContext should return a background context when cancelCtx is nil")
	}
	m.height = 8
	if got := m.filePage().previewHeight(); got != 4 {
		t.Fatalf("small preview height = %d, want 4", got)
	}
	m.height = 80
	if got := m.filePage().previewHeight(); got != 8 {
		t.Fatalf("large preview height = %d, want 8", got)
	}
}

func TestSFTPScrollStateTracksCursor(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.height = 18
	for i := 0; i < 30; i++ {
		m.files.panels[local].files = append(m.files.panels[local].files, sftp.FileEntry{Name: fmt.Sprintf("file-%02d.txt", i)})
	}

	for i := 0; i < 15; i++ {
		m = updateModel(m, keyDown())
	}

	visible := m.filePage().layout().listRows
	if m.files.panels[local].cursor.offset == 0 {
		t.Fatal("scroll should advance when cursor moves below the visible list")
	}
	if m.files.panels[local].cursor.index < m.files.panels[local].cursor.offset || m.files.panels[local].cursor.index >= m.files.panels[local].cursor.offset+visible {
		t.Fatalf("cursor %d should be visible in scroll window [%d,%d)", m.files.panels[local].cursor.index, m.files.panels[local].cursor.offset, m.files.panels[local].cursor.offset+visible)
	}
}

func TestSFTPPanelHeightMatchesVisibleRows(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.height = 24

	for _, transferring := range []bool{false, true} {
		m.files.transfer.active = transferring
		p := m.filePage()
		rows := p.layout().listRows
		view := p.renderPanel(local, 52, rows+sftpPanelRowsAroundList)
		if got := strings.Count(view, "\n") + 1 - sftpPanelRowsAroundList; got != rows {
			t.Fatalf("panel list rows = %d, want %d (transfer=%v)", got, rows, transferring)
		}
	}
}

func TestReadPreviewBytesLimitsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 8192)), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := readPreviewBytes(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 4096 {
		t.Fatalf("preview length = %d, want 4096", len(data))
	}
}

func TestValidateRenameNameRejectsPaths(t *testing.T) {
	for _, name := range []string{"../x", "dir/file", `dir\file`, ".", "..", " padded"} {
		if err := validateRenameName(name); err == nil {
			t.Fatalf("validateRenameName(%q) should reject invalid file names", name)
		}
	}
	if err := validateRenameName("renamed.txt"); err != nil {
		t.Fatalf("validateRenameName valid name returned %v", err)
	}
}

func TestSFTPConfirmRenameRejectsPathInput(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, "old.txt")
	if err := os.WriteFile(oldPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "old.txt"}}
	m.files.panels[local].cursor.index = 1
	m.files.focus = 0
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "../moved.txt"

	m.filePage().confirmRename()

	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("original file should remain after invalid rename: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "..", "moved.txt")); err == nil {
		t.Fatal("invalid rename should not move file outside current directory")
	}
	if !strings.Contains(m.statusMsg, "path separators") {
		t.Fatalf("statusMsg = %q, want path separator error", m.statusMsg)
	}
}

func TestSFTPExitDuringTransferCancelsAndLeavesSFTP(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.transfer.active = true
	cancelled := false
	m.files.transfer.cancel = func() { cancelled = true }

	m = updateModel(m, keyMsg("q"))

	if !cancelled {
		t.Fatal("exit should cancel the active transfer")
	}
	if m.files.transfer.active {
		t.Fatal("exit should clear transferring state after synchronous cancellation")
	}
	if m.screen != ScreenMain {
		t.Fatal("exit should return to main screen")
	}
}

func TestStaleSFTPTransferResultKeepsTickAlive(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.statusMsg = "visible"
	m.statusTicks = 1
	m.files.transfer.id = 2
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 1)

	m = updateModel(m, sftpTransferResult{id: 1, err: context.Canceled, request: sftp.SyncRequest{Direction: sftp.SyncDownload}})
	updated, cmd := m.Update(tickMsg{})
	m = updated.(Model)

	if !m.files.transfer.active {
		t.Fatal("stale transfer result should not stop the current transfer")
	}
	if m.statusMsg != "" {
		t.Fatal("tick should continue processing status countdown after stale result")
	}
	if cmd == nil {
		t.Fatal("tick should continue scheduling the next tick after stale result")
	}
}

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
	m.trafficHist = map[int][]int64{999: []int64{1, 2, 3}}

	var total int64
	start := time.Now()
	for i := int64(0); i < 125; i++ {
		total += i
		conn.SetStats(total, total)
		m.manager.Sample(start.Add(time.Duration(i) * time.Second))
		m.sampleTunnelTraffic()
	}

	if _, ok := m.trafficHist[999]; ok {
		t.Fatal("traffic history should drop stale tunnel IDs")
	}
	history := m.trafficHist[tun.ID()]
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

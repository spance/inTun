package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tui/components"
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

	if m.screen != components.ScreenMain {
		t.Errorf("initial screen = %v, want %v", m.screen, components.ScreenMain)
	}

	m = updateModel(m, keyMsg("c"))
	if m.screen != components.ScreenSelectHost {
		t.Errorf("after 'c' key, screen = %v, want %v", m.screen, components.ScreenSelectHost)
	}

	m = updateModel(m, keyEnter())
	if m.screen != components.ScreenSelectType {
		t.Errorf("after Enter in host select, screen = %v, want %v", m.screen, components.ScreenSelectType)
	}

	m = updateModel(m, keyEnter())
	if m.screen != components.ScreenInputPort {
		t.Errorf("after Enter in type select, screen = %v, want %v", m.screen, components.ScreenInputPort)
	}
}

func TestModelBackNavigation(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	if m.screen != components.ScreenSelectHost {
		t.Errorf("'c' should go to ScreenSelectHost, got %v", m.screen)
	}

	m = updateModel(m, keyEsc())
	if m.screen != components.ScreenMain {
		t.Errorf("Esc from host select should return to main screen, got %v", m.screen)
	}

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	if m.screen != components.ScreenSelectType {
		t.Errorf("Enter from host select should go to ScreenSelectType, got %v", m.screen)
	}

	m = updateModel(m, keyEsc())
	if m.screen != components.ScreenSelectHost {
		t.Errorf("Esc from type select should return to host select, got %v", m.screen)
	}

	m = updateModel(m, keyEnter())
	if m.screen != components.ScreenSelectType {
		t.Errorf("Enter should go to ScreenSelectType again, got %v", m.screen)
	}

	m = updateModel(m, keyEnter())
	if m.screen != components.ScreenInputPort {
		t.Errorf("Enter from type select should go to ScreenInputPort, got %v", m.screen)
	}

	m = updateModel(m, keyEsc())
	if m.screen != components.ScreenSelectType {
		t.Errorf("Esc from port input should return to type select, got %v", m.screen)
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
	m.manager.Create(tunnel.CreateRequest{Name: "live-tunnel", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"}})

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
	tun, _ := m.manager.Create(tunnel.CreateRequest{Name: "stopped-tunnel", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"}})
	m.manager.Stop(tun.ID())

	_, cmd := m.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("'q' with only stopped tunnels should quit immediately")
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

func TestStatusConfirmWaitsForUserOK(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.setStatusConfirm("SFTP upload complete")

	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})

	if m.notice.Message == "" || !m.notice.RequireAck {
		t.Fatalf("confirmed status should not auto-dismiss, msg=%q confirm=%v", m.notice.Message, m.notice.RequireAck)
	}

	m = updateModel(m, keyEnter())
	if m.notice.Message != "" || m.notice.RequireAck {
		t.Fatalf("Enter should clear confirmed status, msg=%q confirm=%v", m.notice.Message, m.notice.RequireAck)
	}
}

func TestAutoStatusStillExpires(t *testing.T) {
	m := newTestModel(nil)
	m.setStatusMsg("short notice")

	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})
	m = updateModel(m, tickMsg{})

	if m.notice.Message != "" || m.notice.RequireAck {
		t.Fatalf("auto status should expire, msg=%q confirm=%v", m.notice.Message, m.notice.RequireAck)
	}
}

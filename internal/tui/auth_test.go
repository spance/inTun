package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
)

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

func TestViewPromptModeHostKey(t *testing.T) {
	m := newTestModelWithTunnel()
	normal := stripANSI(m.View().Content)

	respChan := make(chan session.AuthResponse, 1)
	req := session.AuthRequest{
		Type:        session.AuthRequestHostKey,
		Host:        "test@example.com",
		Fingerprint: "SHA256:abc123",
		Response:    respChan,
	}
	m.auth.current = &req

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Auth Required") {
		t.Error("Prompt mode should show 'Auth Required'")
	}
	if !strings.Contains(clean, "test@example.com") {
		t.Error("Prompt mode should show host")
	}
	if !strings.Contains(clean, "SHA256:abc123") {
		t.Error("Prompt mode should show fingerprint")
	}
	if !strings.Contains(clean, "Accept") {
		t.Error("Prompt mode should show Accept option")
	}
	if lineIndex(clean, "Name") != lineIndex(normal, "Name") {
		t.Error("Prompt should overlay the main screen without pushing the table down")
	}
}

func TestViewPromptModePassword(t *testing.T) {
	m := newTestModelWithTunnel()
	m.auth.input = "testpassword"

	respChan := make(chan session.AuthResponse, 1)
	req := session.AuthRequest{
		Type:       session.AuthRequestPassword,
		Host:       "user@example.com",
		RetryCount: 1,
		Response:   respChan,
	}
	m.auth.current = &req

	output := m.View().Content
	clean := stripANSI(output)

	if !strings.Contains(clean, "Password") {
		t.Error("Password prompt should show 'Password'")
	}
	if !strings.Contains(clean, "attempt") {
		t.Error("Password prompt should show attempt count")
	}
	maskLen := strings.Count(clean, "*")
	if maskLen < 5 {
		t.Error("Password prompt should mask input with asterisks")
	}
}

func TestViewPromptOverlayFitsMinimumWidth(t *testing.T) {
	m := newTestModelWithTunnel()
	m.width = 80
	m.height = 20
	m.auth.input = strings.Repeat("x", 120)

	respChan := make(chan session.AuthResponse, 1)
	req := session.AuthRequest{
		Type:       session.AuthRequestPassword,
		Host:       "very-long-user-name@very-long-host-name.example.com",
		RetryCount: 1,
		Response:   respChan,
	}
	m.auth.current = &req

	output := m.View().Content
	clean := stripANSI(output)

	for _, line := range strings.Split(clean, "\n") {
		if width := lipgloss.Width(line); width > 80 {
			t.Fatalf("line width = %d, want <= 80: %q", width, line)
		}
	}
}

func TestPromptExpirySkipsCancelledQueueAndIsolatesRestart(t *testing.T) {
	old, cancel := context.WithCancel(t.Context())
	defer cancel()
	requests := make(session.Prompts, 3)
	m := newTestModel(nil)
	defer m.Close()
	m.auth.inbox = requests
	for _, ctx := range []context.Context{old, old, t.Context()} {
		requests <- session.AuthRequest{ID: 1, Type: session.AuthRequestPassword, Done: ctx.Done(), Response: make(chan session.AuthResponse, 1)}
	}
	first, expiry := m.Update(m.auth.listen(t.Context())())
	m = updateModel(first.(Model), keyMsg("a"))
	previous := m.auth.current
	if m.auth.input != "a" || len(requests) != 2 {
		t.Fatal("prompt did not retain focus")
	}
	cancel()
	expired := expiry()
	cleared, next := m.Update(expired)
	m = cleared.(Model)
	if m.auth.current != nil || m.auth.input != "" {
		t.Fatal("expired prompt retained input")
	}
	m = updateModel(m, next())
	active := m.auth.current
	if active == nil || active.Expired() || len(requests) != 0 {
		t.Fatal("restart did not get a fresh prompt")
	}
	m = updateModel(m, expired)
	m = updateModel(m, tea.PasteMsg{Content: "ar"})
	m = updateModel(m, keyEnter())
	if len(previous.Response) != 0 || len(active.Response) != 1 || (<-active.Response).Password != "ar" || m.auth.input != "" {
		t.Fatal("prompt response or input leaked between runs")
	}
}

func TestChallengeTextIsVisibleButSecretIsMasked(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m = updateModel(m, authRequestMsg{session.AuthRequest{
		Type: session.AuthRequestPassword, Question: "\x1b[31mVerification\x1b[0m code:", Response: make(chan session.AuthResponse, 1),
	}})
	m = updateModel(m, tea.PasteMsg{Content: "private-value"})
	view := stripANSI(m.View().Content)
	if !strings.Contains(view, "Verification code:") || strings.Contains(view, "private-value") {
		t.Fatal("challenge was hidden or secret rendered in clear text")
	}
	m = updateModel(m, keyEsc())
	if m.auth.current != nil || m.auth.input != "" {
		t.Fatal("Esc did not clear authentication state")
	}
}

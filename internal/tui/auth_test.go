package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
)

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

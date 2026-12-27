package prompt

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
)

func TestPromptHandoffKeepsSecretsIsolated(t *testing.T) {
	q := make(session.Prompts, 2)
	expired := make(chan struct{})
	close(expired)
	q <- session.AuthRequest{Done: expired, Response: make(chan session.AuthResponse, 1)}
	first := session.AuthRequest{Type: session.AuthRequestPassword, Response: make(chan session.AuthResponse, 1)}
	q <- first
	a := New(q)
	ctx := t.Context()
	next := a.Listen(ctx)().(RequestMsg)
	a.Show(ctx, next.Request)
	a.Paste("hidden")
	a.Paste("rejected\n")
	if view := a.View(80).Content; strings.Contains(view, "hidden") || !strings.Contains(view, "[******]") {
		t.Fatal("unexpected password mask")
	}
	cmd := a.Key(ctx, tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || a.Active() || a.input != "" || len(first.Response) != 1 {
		t.Fatal("challenge did not finish exactly once")
	}
	if got := <-first.Response; !got.Accept || got.Password != "hidden" {
		t.Fatal("unexpected answer")
	}
	second := session.AuthRequest{Type: session.AuthRequestHostKey, Response: make(chan session.AuthResponse, 1)}
	q <- second
	a.Show(ctx, cmd().(RequestMsg).Request)
	a.Paste("a")
	if a.Dismiss(ctx, first.Response) != nil || !a.Active() || a.input != "" || len(second.Response) != 0 {
		t.Fatal("stale dismissal or paste affected host verification")
	}
	close(q)
	if msg := a.Key(ctx, tea.KeyPressMsg{Code: tea.KeyEscape})(); msg != nil || a.Active() {
		t.Fatal("closed queue did not terminate")
	}
}

func TestExpiredChallengeCannotSubmitEdits(t *testing.T) {
	ctx := t.Context()
	done := make(chan struct{})
	req := session.AuthRequest{Type: session.AuthRequestPassphrase, Done: done, Response: make(chan session.AuthResponse, 1)}
	a := New(nil)
	watch := a.Show(ctx, req)
	a.Paste("a\u754c")
	a.Key(ctx, tea.KeyPressMsg{Code: tea.KeyBackspace})
	a.Key(ctx, tea.KeyPressMsg{Code: tea.KeySpace})
	if a.input != "a " {
		t.Fatal("editing split a multibyte character")
	}
	close(done)
	expiry := watch().(ExpiredMsg)
	if a.AcceptsText() || expiry.Response != req.Response {
		t.Fatal("expired challenge still accepts text")
	}
	a.Key(ctx, tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(req.Response) != 0 || a.Active() || a.input != "" {
		t.Fatal("expired challenge accepted or retained a secret")
	}
	if a.Dismiss(ctx, expiry.Response) != nil {
		t.Fatal("duplicate expiry scheduled a second receiver")
	}
}

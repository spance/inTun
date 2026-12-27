package prompt

import (
	"context"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
)

// Model tracks the one active challenge and its private input.
type Model struct {
	inbox   <-chan session.AuthRequest
	current *session.AuthRequest
	input   string
}

// New borrows an inbox. Listen is the sole receiver.
func New(inbox <-chan session.AuthRequest) Model { return Model{inbox: inbox} }

// Active reports whether a prompt currently owns input.
func (a Model) Active() bool { return a.current != nil }

// RequestMsg delivers one challenge to the event loop.
type RequestMsg struct{ Request session.AuthRequest }

// ExpiredMsg identifies the expired prompt, not a reusable tunnel ID.
type ExpiredMsg struct{ Response chan session.AuthResponse }

// Only one command receives from the inbox. A displayed prompt owns the next receive.
func (a Model) Listen(ctx context.Context) tea.Cmd {
	inbox := a.inbox
	return func() tea.Msg {
		for {
			select {
			case <-ctx.Done():
				return nil
			case request, ok := <-inbox:
				if !ok {
					return nil
				}
				if request.Response != nil && !request.Expired() {
					return RequestMsg{request}
				}
			}
		}
	}
}

// Show installs one live request and watches only its cancellation.
func (a *Model) Show(ctx context.Context, request session.AuthRequest) tea.Cmd {
	if a.current != nil {
		return nil
	}
	if request.Expired() || request.Response == nil {
		return a.Listen(ctx)
	}
	a.current = &request
	a.input = ""
	if request.Done == nil {
		return nil
	}
	return func() tea.Msg {
		select {
		case <-request.Done:
			return ExpiredMsg{request.Response}
		case <-ctx.Done():
			return nil
		}
	}
}

// Dismiss clears the matching challenge and resumes listening.
func (a *Model) Dismiss(ctx context.Context, response chan session.AuthResponse) tea.Cmd {
	// A timeout from an earlier run must not dismiss another prompt for the same host.
	if a.current == nil || a.current.Response != response {
		return nil
	}
	a.current, a.input = nil, ""
	return a.Listen(ctx)
}

// AcceptsText excludes expired prompts and host key decisions.
func (a Model) AcceptsText() bool {
	return a.current != nil && a.current.Type != session.AuthRequestHostKey && !a.current.Expired()
}

// Paste accepts a single line without submitting it.
func (a *Model) Paste(value string) {
	if a.AcceptsText() && !strings.ContainsAny(value, "\r\n") {
		a.input += value
	}
}

// Key edits or answers the challenge, resuming the inbox after a decision.
func (a *Model) Key(ctx context.Context, msg tea.KeyMsg) tea.Cmd {
	req := a.current
	if req == nil {
		return nil
	}
	if req.Expired() {
		return a.Dismiss(ctx, req.Response)
	}
	var response session.AuthResponse
	if req.Type == session.AuthRequestHostKey {
		switch msg.String() {
		case "enter", "a":
			response.Accept = true
		case "r", "esc":
		default:
			return nil
		}
	} else {
		switch msg.String() {
		case "enter":
			response = session.AuthResponse{Accept: true, Password: a.input}
		case "esc":
		case "backspace":
			_, size := utf8.DecodeLastRuneInString(a.input)
			a.input = a.input[:len(a.input)-size]
			return nil
		default:
			key := msg.Key()
			if key.Code == tea.KeySpace {
				a.input += " "
			} else {
				a.input += key.Text
			}
			return nil
		}
	}
	select {
	case req.Response <- response:
	case <-req.Done:
	}
	return a.Dismiss(ctx, req.Response)
}

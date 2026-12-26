package tui

import (
	"context"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/session"
)

type authModel struct {
	inbox   <-chan session.AuthRequest
	current *session.AuthRequest
	input   string
}

type authRequestMsg struct{ request session.AuthRequest }
type authExpiredMsg struct{ response chan session.AuthResponse }

// Only one command receives from the inbox. A displayed prompt owns the next receive.
func (a authModel) listen(ctx context.Context) tea.Cmd {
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
					return authRequestMsg{request}
				}
			}
		}
	}
}

func (a *authModel) show(ctx context.Context, request session.AuthRequest) tea.Cmd {
	if a.current != nil {
		return nil
	}
	if request.Expired() || request.Response == nil {
		return a.listen(ctx)
	}
	a.current = &request
	a.input = ""
	if request.Done == nil {
		return nil
	}
	return func() tea.Msg {
		select {
		case <-request.Done:
			return authExpiredMsg{request.Response}
		case <-ctx.Done():
			return nil
		}
	}
}

func (a *authModel) dismiss(ctx context.Context, response chan session.AuthResponse) tea.Cmd {
	// A timeout from an earlier run must not dismiss another prompt for the same host.
	if a.current == nil || a.current.Response != response {
		return nil
	}
	a.current, a.input = nil, ""
	return a.listen(ctx)
}

func (a authModel) acceptsText() bool {
	return a.current != nil && a.current.Type != session.AuthRequestHostKey && !a.current.Expired()
}

func (a *authModel) paste(value string) {
	if a.acceptsText() && !strings.ContainsAny(value, "\r\n") {
		a.input += value
	}
}

func (a *authModel) key(ctx context.Context, msg tea.KeyMsg) tea.Cmd {
	req := a.current
	if req.Expired() {
		return a.dismiss(ctx, req.Response)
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
	return a.dismiss(ctx, req.Response)
}

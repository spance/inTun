package session

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// AuthRequestType selects the UI challenge; only host keys use a yes/no response.
type AuthRequestType int

const (
	AuthRequestHostKey AuthRequestType = iota
	AuthRequestPassword
	AuthRequestPassphrase
)

// AuthRequest binds a challenge to its own lifetime and one buffered response.
type AuthRequest struct {
	ID          int
	Type        AuthRequestType
	Host        string
	Fingerprint string
	RetryCount  int
	Question    string
	Done        <-chan struct{}
	Response    chan AuthResponse
}

// Expired reports whether the caller has stopped waiting.
func (r AuthRequest) Expired() bool {
	select {
	case <-r.Done:
		return true
	default:
		return false
	}
}

// AuthResponse carries the decision and, for secret prompts, the unlogged answer.
type AuthResponse struct {
	Accept   bool
	Password string
}

// AuthContext scopes prompts to a tunnel run and a per-question timeout.
type AuthContext struct {
	Prompt   Prompter
	Cancel   context.Context
	TunnelID int
	Timeout  time.Duration
}

// Context falls back to a non-cancelable context when no parent was provided.
func (c *AuthContext) Context() context.Context {
	if c != nil && c.Cancel != nil {
		return c.Cancel
	}
	return context.Background()
}

// WithContext isolates per-run and per-handshake changes from the parent.
func (c *AuthContext) WithContext(ctx context.Context) *AuthContext {
	var child AuthContext
	if c != nil {
		child = *c
	}
	child.Cancel = ctx
	return &child
}

// Prompter must respect cancellation even while another question owns the UI.
type Prompter func(context.Context, AuthRequest) (AuthResponse, error)

// Prompts serializes interaction at the terminal. The caller owns the request lifetime.
type Prompts chan AuthRequest

// Ask queues a challenge and waits for its own answer or cancellation.
func (q Prompts) Ask(ctx context.Context, request AuthRequest) (AuthResponse, error) {
	if err := ctx.Err(); err != nil {
		return AuthResponse{}, err
	}
	request.Done = ctx.Done()
	request.Response = make(chan AuthResponse, 1)
	select {
	case <-ctx.Done():
		return AuthResponse{}, ctx.Err()
	case q <- request:
	}
	select {
	case <-ctx.Done():
		return AuthResponse{}, ctx.Err()
	case response := <-request.Response:
		return response, ctx.Err()
	}
}

// Request applies a fresh deadline, including queue wait time, to one challenge.
func (a *AuthContext) Request(request AuthRequest) (AuthResponse, error) {
	if a == nil || a.Prompt == nil {
		return AuthResponse{}, errors.New("authentication prompt unavailable")
	}
	timeout := a.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(a.Context(), timeout)
	defer cancel()
	response, err := a.Prompt(ctx, request)
	if errors.Is(err, context.Canceled) {
		return AuthResponse{}, fmt.Errorf("authentication cancelled: %w", err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return AuthResponse{}, fmt.Errorf("authentication timeout: %w", err)
	}
	return response, err
}

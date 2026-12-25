package session

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type AuthRequestType int

const (
	AuthRequestHostKey AuthRequestType = iota
	AuthRequestPassword
	AuthRequestPassphrase
)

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

func (r AuthRequest) Expired() bool {
	select {
	case <-r.Done:
		return true
	default:
		return false
	}
}

type AuthResponse struct {
	Accept   bool
	Password string
}

type AuthContext struct {
	Prompt   Prompter
	Cancel   context.Context
	TunnelID int
	Timeout  time.Duration
}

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

type Prompter func(context.Context, AuthRequest) (AuthResponse, error)

// Prompts serializes interaction at the terminal. The caller owns the request lifetime.
type Prompts chan AuthRequest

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

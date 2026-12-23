package session

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestAuthRequestDeadlineCoversQueueAndInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := make(Prompts)
		auth := AuthContext{Prompt: q.Ask, Timeout: 30 * time.Second}
		done := make(chan error, 1)
		go func() {
			_, err := auth.Request(AuthRequest{Type: AuthRequestPassword})
			done <- err
		}()
		time.Sleep(20 * time.Second)
		req := <-q
		if req.Expired() {
			t.Fatal("prompt expired early")
		}
		time.Sleep(11 * time.Second)
		synctest.Wait()
		if !req.Expired() {
			t.Fatal("starting input reset the deadline")
		}
		if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	})
}

func TestAuthRequestCancellation(t *testing.T) {
	q := make(Prompts, 1)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	auth := AuthContext{Prompt: q.Ask, Cancel: ctx}
	if _, err := auth.Request(AuthRequest{}); !errors.Is(err, context.Canceled) || len(q) != 0 {
		t.Fatalf("cancelled request queued: len=%d, err=%v", len(q), err)
	}
	auth.Prompt = nil
	if _, err := auth.Request(AuthRequest{}); err == nil {
		t.Fatal("missing prompt handler accepted")
	}
}

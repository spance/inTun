package platform

import (
	"context"
	"errors"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/spance/intun/internal/session"
)

func TestHandshakeWaitsForUserButNotSilentNetwork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := net.Pipe()
		defer conn.Close()
		defer peer.Close()
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		var watch handshakeWatch
		ask := watch.wrap(func(ctx context.Context, _ session.AuthRequest) (session.AuthResponse, error) {
			time.Sleep(2 * networkTimeout)
			return session.AuthResponse{Accept: true}, ctx.Err()
		})
		stop := watch.start(ctx, conn, cancel)
		if _, err := ask(ctx, session.AuthRequest{}); err != nil {
			t.Fatalf("transport timed out while prompting: %v", err)
		}
		time.Sleep(networkTimeout + time.Millisecond)
		synctest.Wait()
		if !errors.Is(stop(), context.DeadlineExceeded) {
			t.Fatal("watchdog did not resume")
		}
		if _, err := peer.Read(make([]byte, 1)); err == nil {
			t.Fatal("silent connection was not closed")
		}
	})
}

func TestHandshakeDisarmsBeforeReturningConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := net.Pipe()
		defer conn.Close()
		defer peer.Close()
		ctx, cancel := context.WithCancelCause(t.Context())
		var watch handshakeWatch
		stop := watch.start(ctx, conn, cancel)
		if err := stop(); err != nil {
			t.Fatal(err)
		}
		cancel(nil)
		time.Sleep(2 * networkTimeout)
		synctest.Wait()
		if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatalf("successful handshake lost the connection: %v", err)
		}
	})
}

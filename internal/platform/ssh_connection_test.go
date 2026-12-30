package platform

import (
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/spance/intun/internal/session"
	"golang.org/x/crypto/ssh"
)

type globalRequestFunc func(name string, wantReply bool, payload []byte) (bool, []byte, error)

func (f globalRequestFunc) SendRequest(name string, wantReply bool, payload []byte) (bool, []byte, error) {
	return f(name, wantReply, payload)
}

func TestSendGlobalRequestWithTimeout(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		requester := globalRequestFunc(func(name string, wantReply bool, _ []byte) (bool, []byte, error) {
			if name != "keepalive@openssh.org" || !wantReply {
				return false, nil, errors.New("unexpected keepalive request")
			}
			return true, nil, nil
		})
		if latency, err := sendGlobalRequestWithTimeout(t.Context(), requester, time.Second); err != nil || latency <= 0 {
			t.Fatalf("latency=%v err=%v", latency, err)
		}
	})

	t.Run("within one clock tick", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			requester := globalRequestFunc(func(string, bool, []byte) (bool, []byte, error) {
				return true, nil, nil
			})
			latency, err := sendGlobalRequestWithTimeout(t.Context(), requester, time.Second)
			if err != nil || latency <= 0 || latency >= time.Millisecond {
				t.Fatalf("instant reply must be known and below 1 ms: %v, %v", latency, err)
			}
		})
	})

	t.Run("error", func(t *testing.T) {
		want := errors.New("request failed")
		requester := globalRequestFunc(func(string, bool, []byte) (bool, []byte, error) {
			return false, nil, want
		})
		if _, err := sendGlobalRequestWithTimeout(t.Context(), requester, time.Second); !errors.Is(err, want) {
			t.Fatalf("error = %v, want %v", err, want)
		}
	})
}

type silentSSH struct {
	ssh.Conn
	started, closed chan struct{}
}

func silentConnection(t *testing.T) (*SSHConnection, *silentSSH) {
	c := newSSHConnection(t.Context())
	transport := &silentSSH{started: make(chan struct{}), closed: make(chan struct{})}
	c.attachClient(&ssh.Client{Conn: transport}, false)
	return c, transport
}

func (s *silentSSH) SendRequest(string, bool, []byte) (bool, []byte, error) {
	close(s.started)
	<-s.closed
	return false, nil, errors.New("closed")
}

func (s *silentSSH) Close() error {
	close(s.closed)
	return nil
}

func TestKeepaliveTimeoutPrecedesTransportClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, transport := silentConnection(t)
		var cause *session.Failure
		c.Observe(func(state session.State) {
			select {
			case <-transport.closed:
				t.Error("transport closed before timeout was published")
			default:
			}
			cause = state.Failure
		})
		start := time.Now()
		c.sendKeepalive(newSSHActivity())
		if time.Since(start) != 5*time.Second || cause == nil ||
			cause.Code != session.FailureSSHKeepalive || !strings.Contains(cause.Detail, "timed out") {
			t.Fatalf("failure after %s: %v", time.Since(start), cause)
		}
		select {
		case <-transport.closed:
		default:
			t.Fatal("timeout did not close the request transport")
		}
	})
}

func TestStopDuringKeepalive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, transport := silentConnection(t)
		go c.sendKeepalive(newSSHActivity())
		<-transport.started
		if err := c.Stop(); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if err := c.Error(); err != "" {
			t.Fatalf("manual stop reported a failure: %s", err)
		}
	})
}

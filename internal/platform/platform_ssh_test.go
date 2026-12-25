package platform

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
)

func TestSetConnectionLostDoesNotOverwriteExistingError(t *testing.T) {
	conn := &SSHConnection{}

	conn.fail(session.NewFailure(session.FailureRemoteListen, "test", errors.New("bind: address already in use")))
	conn.fail(session.NewFailure(session.FailureSSHConnectionLost, "test", errors.New("use of closed network connection")))

	if got := conn.Error(); got != "REMOTE_LISTEN_FAILED: bind: address already in use" {
		t.Fatalf("Error() = %q, want original remote listen error", got)
	}
	if conn.IsRunning() {
		t.Fatal("connection should not be running after setError")
	}
}

func TestSetConnectionLostStoresLossWhenNoEarlierError(t *testing.T) {
	conn := &SSHConnection{}

	conn.fail(session.NewFailure(session.FailureSSHConnectionLost, "test", errors.New("EOF")))

	if got := conn.Error(); got != "SSH_CONNECTION_LOST: EOF" {
		t.Fatalf("Error() = %q, want connection lost error", got)
	}
}

func TestTunnelTypeStringUnknownFallback(t *testing.T) {
	tests := []struct {
		tunnelType session.TunnelType
		want       string
	}{
		{session.Local, "Local"},
		{session.Remote, "Remote"},
		{session.Dynamic, "Dynamic"},
		{session.TunnelType(99), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.tunnelType.String(); got != tt.want {
			t.Fatalf("TunnelType(%d).String() = %q, want %q", tt.tunnelType, got, tt.want)
		}
	}
}

func TestNewExecutorReturnsSSHExecutor(t *testing.T) {
	if _, ok := NewExecutor().(*SSHExecutor); !ok {
		t.Fatal("NewExecutor should return *SSHExecutor")
	}
}

func TestSSHConnectionStateHelpers(t *testing.T) {
	conn := &SSHConnection{}
	if conn.IsRunning() {
		t.Fatal("new connection should not be running before it is ready")
	}
	conn.setReady()
	if !conn.IsRunning() {
		t.Fatal("setReady should mark connection running")
	}

	closer := &countingCloser{}
	conn.addForward(closer)
	conn.fail(session.NewFailure(session.FailureUnknown, "test", errors.New("closed")))
	if conn.IsRunning() {
		t.Fatal("setError should mark connection not running")
	}
	if len(conn.forwards) != 0 {
		t.Fatal("failed connection retained its forward")
	}
	if err := conn.Stop(); err != nil {
		t.Fatal(err)
	}
	if closer.closed != 1 {
		t.Fatalf("forward close count = %d, want 1", closer.closed)
	}
	if err := conn.Stop(); err != nil {
		t.Fatal(err)
	}
	if closer.closed != 1 {
		t.Fatalf("Stop should be idempotent, close count = %d", closer.closed)
	}
}

func TestSSHConnectionRejectsForwardAfterStop(t *testing.T) {
	conn := newSSHConnection(t.Context())
	if err := conn.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-conn.ctx.Done():
	default:
		t.Fatal("Stop should cancel the connection lifetime")
	}
	closer := &countingCloser{}
	if conn.addForward(closer) {
		t.Fatal("stopped connection should reject a new forward")
	}
	if closer.closed != 1 {
		t.Fatalf("rejected forward close count = %d, want 1", closer.closed)
	}
}

func TestFailConnectionClosesForwardResources(t *testing.T) {
	conn := &SSHConnection{}
	closer := &countingCloser{}
	if !conn.addForward(closer) {
		t.Fatal("active connection should accept forward")
	}
	conn.fail(session.NewFailure(session.FailureUDPRelay, "test", errors.New("EOF")))
	if closer.closed != 1 {
		t.Fatalf("failed connection forward close count = %d, want 1", closer.closed)
	}
	if conn.IsRunning() || conn.Error() != "UDP_RELAY_FAILED: EOF" {
		t.Fatalf("failed connection state = running:%v error:%q", conn.IsRunning(), conn.Error())
	}
}

func TestSSHConnectionStatsAndSFTPUnavailable(t *testing.T) {
	conn := &SSHConnection{}
	conn.totalUpload.Store(10)
	conn.totalDownload.Store(20)

	upload, download := conn.GetStats()
	if upload != 10 || download != 20 {
		t.Fatalf("GetStats = %d/%d, want 10/20", upload, download)
	}
	if latency := conn.Latency(); latency != 0 {
		t.Fatalf("Ping without client = %v, want 0", latency)
	}
	if _, err := conn.NewSFTPClient(); err == nil || !strings.Contains(err.Error(), "connection not available") {
		t.Fatalf("NewSFTPClient error = %v, want connection not available", err)
	}
}

func TestSSHExecutorConnectEarlyFailures(t *testing.T) {
	exec := &SSHExecutor{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	conn, err := exec.Connect(&session.AuthContext{Cancel: ctx}, &session.SSHConfig{Host: "example.com"}, session.ForwardSpec{Type: session.Local, Protocol: session.TCP, LocalAddr: "1", RemoteAddr: "2"})
	if err != nil {
		t.Fatal(err)
	}
	waitForConnectionError(t, conn, "CANCELLED")

	conn, err = exec.Connect(nil, &session.SSHConfig{}, session.ForwardSpec{Type: session.Local, Protocol: session.TCP, LocalAddr: "1", RemoteAddr: "2"})
	if err != nil {
		t.Fatal(err)
	}
	waitForConnectionError(t, conn, "no host specified")
}

type countingCloser struct {
	closed int
}

func (c *countingCloser) Close() error {
	c.closed++
	return nil
}

func waitForConnectionError(t *testing.T, conn session.Connection, want string) {
	t.Helper()
	result := make(chan *session.Failure, 1)
	conn.Observe(func(state session.State) {
		if state.Failure != nil {
			result <- state.Failure
		}
	})
	select {
	case failure := <-result:
		if !strings.Contains(failure.Error(), want) {
			t.Fatalf("failure = %v, want substring %q", failure, want)
		}
	case <-time.After(time.Second):
		t.Fatal("expected failure event")
	}
}

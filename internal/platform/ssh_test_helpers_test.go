package platform

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/spance/intun/internal/session"
)

func newIntegrationAuthContext(t *testing.T) *session.AuthContext {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	reqCh := make(chan session.AuthRequest)
	t.Cleanup(cancel)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case req := <-reqCh:
				switch req.Type {
				case session.AuthRequestHostKey:
					req.Response <- session.AuthResponse{Accept: true}
				case session.AuthRequestPassword:
					req.Response <- session.AuthResponse{Accept: true, Password: "testpass"}
				default:
					req.Response <- session.AuthResponse{}
				}
			}
		}
	}()

	return &session.AuthContext{
		Prompt:  session.Prompts(reqCh).Ask,
		Cancel:  ctx,
		Timeout: time.Second,
	}
}

func newIntegrationSigner(t *testing.T) ssh.Signer {
	t.Helper()

	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func waitForSSHConnectionReady(t *testing.T, conn *SSHConnection) {
	t.Helper()

	waitForCondition(t, func() bool {
		conn.mu.RLock()
		defer conn.mu.RUnlock()
		if conn.state.Failure != nil {
			t.Fatalf("connection failed before becoming ready: %s", conn.state.Failure)
		}
		return !conn.state.ReadyAt.IsZero() && !conn.exited
	})
}

func waitForForwardListener(t *testing.T, conn *SSHConnection) net.Listener {
	t.Helper()

	var listener net.Listener
	waitForCondition(t, func() bool {
		conn.mu.RLock()
		defer conn.mu.RUnlock()
		if conn.state.Failure != nil {
			t.Fatalf("connection failed before listener became ready: %s", conn.state.Failure)
		}
		if len(conn.forwards) == 0 {
			return false
		}
		var ok bool
		listener, ok = conn.forwards[0].(net.Listener)
		if !ok {
			t.Fatalf("forward %T is not a net.Listener", conn.forwards[0])
		}
		return true
	})
	return listener
}

func waitForUDPForwardRuntime(t *testing.T, conn *SSHConnection) *udpForwardRuntime {
	t.Helper()

	var forward *udpForwardRuntime
	waitForCondition(t, func() bool {
		conn.mu.RLock()
		defer conn.mu.RUnlock()
		if conn.state.Failure != nil {
			t.Fatalf("connection failed before UDP forward became ready: %s", conn.state.Failure)
		}
		if len(conn.forwards) == 0 {
			return false
		}
		var ok bool
		forward, ok = conn.forwards[0].(*udpForwardRuntime)
		if !ok {
			t.Fatalf("forward %T is not a local UDP forward", conn.forwards[0])
		}
		return !conn.state.ReadyAt.IsZero()
	})
	return forward
}

func waitForCondition(t *testing.T, ready func() bool) {
	t.Helper()

	deadline := time.After(3 * time.Second)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-deadline:
			t.Fatal("condition did not become ready")
		case <-ticker.C:
			if ready() {
				return
			}
		}
	}
}

func startEchoServer(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}()
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("echo server did not stop")
		}
	})
	return listener.Addr().String()
}

func startUDPEchoServer(t *testing.T) string {
	t.Helper()

	listener, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buffer := make([]byte, 65507)
		for {
			n, peer, err := listener.ReadFromUDP(buffer)
			if err != nil {
				return
			}
			_, _ = listener.WriteToUDP(buffer[:n], peer)
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("UDP echo server did not stop")
		}
	})
	return listener.LocalAddr().String()
}

func roundTripTCP(t *testing.T, addr string, message string) {
	t.Helper()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte(message)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len(message))
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(buf)) != message {
		t.Fatalf("round-trip = %q, want %q", string(buf), message)
	}
}

func (c *SSHConnection) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return !c.state.ReadyAt.IsZero() && !c.exited
}

func (c *SSHConnection) Error() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state.Failure.Error()
}

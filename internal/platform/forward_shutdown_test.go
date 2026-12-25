package platform

import (
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
)

func shutdownTestTunnel(t *testing.T, kind session.TunnelType) (*SSHConnection, net.Listener) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	server := startTestSSHServer(t, root)
	server.ignoreCancelReply.Store(true)
	spec := session.ForwardSpec{Type: kind, Protocol: session.TCP, LocalAddr: "127.0.0.1:0"}
	if kind == session.Remote {
		spec.RemoteAddr = "127.0.0.1:0"
		spec.LocalAddr = "127.0.0.1:1234"
	}
	raw, err := NewExecutor().Connect(newIntegrationAuthContext(t), server.config(), spec)
	if err != nil {
		t.Fatal(err)
	}
	conn := raw.(*SSHConnection)
	t.Cleanup(func() { _ = conn.Stop() })
	waitForSSHConnectionReady(t, conn)
	return conn, waitForForwardListener(t, conn)
}

func TestStopRemoteWithoutCancelReply(t *testing.T) {
	conn, _ := shutdownTestTunnel(t, session.Remote)
	client := conn.activeClient()
	done := make(chan struct{})
	go func() {
		_ = conn.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		_ = client.Close()
		t.Fatal("Stop waited for the remote cancel-tcpip-forward response")
	}
}

func TestStopInterruptsSOCKSHandshake(t *testing.T) {
	conn, listener := shutdownTestTunnel(t, session.Dynamic)
	peer, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	if err := peer.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.Write([]byte{socksVersion, 1, socksNoAuth}); err != nil {
		t.Fatal(err)
	}
	var greeting [2]byte
	if _, err := io.ReadFull(peer, greeting[:]); err != nil {
		t.Fatal(err)
	}
	// Now the server is waiting for a CONNECT request that will never come.
	if err := conn.Stop(); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.Read(greeting[:]); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("handshake survived Stop: %v", err)
	}
}

func TestProxyTCPInterruptsPeerOnCopyFailure(t *testing.T) {
	left, local := net.Pipe()
	right, remote := net.Pipe()
	defer local.Close()
	defer remote.Close()
	if err := left.SetReadDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		proxyTCP(left, right)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("reverse copy blocked after read error")
	}
}

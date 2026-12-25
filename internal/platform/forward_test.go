package platform

import (
	"bytes"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
)

func TestCountedConnTracksReadAndWrite(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	var upload, download atomic.Int64
	counted := NewCountedConn(client, &upload, &download)

	readDone := make(chan error, 1)
	go func() {
		_, err := server.Write([]byte("hello"))
		readDone <- err
	}()

	buf := make([]byte, 5)
	n, err := counted.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 || string(buf) != "hello" || download.Load() != 5 {
		t.Fatalf("Read n=%d buf=%q download=%d, want hello/5", n, string(buf), download.Load())
	}
	if err := <-readDone; err != nil {
		t.Fatal(err)
	}

	writeDone := make(chan []byte, 1)
	go func() {
		data := make([]byte, 5)
		if _, err := io.ReadFull(server, data); err != nil {
			writeDone <- []byte("ERR:" + err.Error())
			return
		}
		writeDone <- data
	}()
	if n, err := counted.Write([]byte("world")); err != nil || n != 5 {
		t.Fatalf("Write n=%d err=%v, want 5 nil", n, err)
	}
	if got := string(<-writeDone); got != "world" {
		t.Fatalf("server read %q, want world", got)
	}
	if upload.Load() != 5 {
		t.Fatalf("upload = %d, want 5", upload.Load())
	}
}

func TestDynamicForwardReturnsFailureWithoutSSHClient(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	client.SetDeadline(time.Now().Add(time.Second))

	done := make(chan struct{})
	go func() {
		newSSHConnection(t.Context()).handleDynamicForward(server)
		close(done)
	}()

	if _, err := client.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		t.Fatal(err)
	}
	greeting := make([]byte, 2)
	if _, err := io.ReadFull(client, greeting); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(greeting, []byte{0x05, 0x00}) {
		t.Fatalf("SOCKS greeting = %#v, want no-auth reply", greeting)
	}

	req := []byte{0x05, 0x01, 0x00, 0x03, byte(len("example.com"))}
	req = append(req, []byte("example.com")...)
	req = append(req, 0x00, 0x50)
	if _, err := client.Write(req); err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, 10)
	if _, err := io.ReadFull(client, reply); err != nil {
		t.Fatal(err)
	}
	if reply[0] != 0x05 || reply[1] != socksHostFail {
		t.Fatalf("SOCKS reply = %#v, want host failure", reply)
	}
	client.Close()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("dynamic forward handler did not exit")
	}
}

func TestDynamicForwardRejectsUnsupportedCommand(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	client.SetDeadline(time.Now().Add(time.Second))

	done := make(chan struct{})
	go func() {
		newSSHConnection(t.Context()).handleDynamicForward(server)
		close(done)
	}()

	if _, err := client.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		t.Fatal(err)
	}
	greeting := make([]byte, 2)
	if _, err := io.ReadFull(client, greeting); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Write([]byte{0x05, 0x02, 0x00, 0x01}); err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, 10)
	if _, err := io.ReadFull(client, reply); err != nil {
		t.Fatal(err)
	}
	if reply[1] != 0x07 {
		t.Fatalf("SOCKS reply = %#v, want command-not-supported", reply)
	}
	client.Close()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("dynamic forward handler did not exit")
	}
}

func TestProxyTCPTransfersBothDirections(t *testing.T) {
	leftProxy, leftPeer := net.Pipe()
	rightProxy, rightPeer := net.Pipe()
	leftPeer.SetDeadline(time.Now().Add(time.Second))
	rightPeer.SetDeadline(time.Now().Add(time.Second))

	done := make(chan struct{})
	go func() {
		proxyTCP(leftProxy, rightProxy)
		close(done)
	}()

	if _, err := leftPeer.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(rightPeer, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "ping" {
		t.Fatalf("right peer read %q, want ping", string(buf))
	}

	if _, err := rightPeer.Write([]byte("pong")); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(leftPeer, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "pong" {
		t.Fatalf("left peer read %q, want pong", string(buf))
	}

	leftPeer.Close()
	rightPeer.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("proxyTCP did not exit after peers closed")
	}
}

func TestStartLocalAndDynamicForwardListeners(t *testing.T) {
	exec := tcpForwarder{}
	localConn := newSSHConnection(t.Context())
	if err := exec.Start(localConn, session.ForwardSpec{Type: session.Local, LocalAddr: "127.0.0.1:0", RemoteAddr: "80"}); err != nil {
		t.Fatal(err)
	}
	if got := localConn.Error(); got != "" {
		t.Fatalf("local forward error = %q, want none", got)
	}
	if len(localConn.forwards) != 1 {
		t.Fatalf("local forward count = %d, want 1 listener", len(localConn.forwards))
	}
	if err := localConn.Stop(); err != nil {
		t.Fatal(err)
	}

	dynamicConn := newSSHConnection(t.Context())
	if err := exec.Start(dynamicConn, session.ForwardSpec{Type: session.Dynamic, LocalAddr: "127.0.0.1:0"}); err != nil {
		t.Fatal(err)
	}
	if got := dynamicConn.Error(); got != "" {
		t.Fatalf("dynamic forward error = %q, want none", got)
	}
	if len(dynamicConn.forwards) != 1 {
		t.Fatalf("dynamic forward count = %d, want 1 listener", len(dynamicConn.forwards))
	}
	if err := dynamicConn.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestStartLocalForwardReportsListenFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	conn := newSSHConnection(t.Context())
	err = (tcpForwarder{}).Start(conn, session.ForwardSpec{Type: session.Local, LocalAddr: listener.Addr().String(), RemoteAddr: "80"})

	if err == nil || !strings.Contains(err.Error(), "LISTEN_FAILED") {
		t.Fatalf("local forward error = %v, want LISTEN_FAILED", err)
	}
}

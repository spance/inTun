package platform

import (
	"testing"

	"github.com/spance/intun/internal/session"
)

func TestForwarderSelection(t *testing.T) {
	executor := &SSHExecutor{}
	forwarder, err := executor.forwarderFor(session.ForwardSpec{Type: session.Local, Protocol: session.TCP})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := forwarder.(tcpForwarder); !ok {
		t.Fatalf("TCP forwarder = %T, want tcpForwarder", forwarder)
	}
	forwarder, err = executor.forwarderFor(session.ForwardSpec{Type: session.Local, Protocol: session.UDP})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := forwarder.(udpForwarder); !ok {
		t.Fatalf("UDP forwarder = %T, want udpForwarder", forwarder)
	}
	if _, err := executor.forwarderFor(session.ForwardSpec{Type: session.Remote, Protocol: session.UDP}); err != nil {
		t.Fatalf("remote UDP should select a forwarder: %v", err)
	}
}

func TestBoundedBufferRetainsPrefixAndDiscardsOverflow(t *testing.T) {
	buffer := newBoundedBuffer(5)
	if n, err := buffer.Write([]byte("abcdef")); err != nil || n != 6 {
		t.Fatalf("Write() = %d/%v, want 6/nil", n, err)
	}
	if n, err := buffer.Write([]byte("more")); err != nil || n != 4 {
		t.Fatalf("overflow Write() = %d/%v, want 4/nil", n, err)
	}
	if got := buffer.String(); got != "abcde" {
		t.Fatalf("buffer = %q, want abcde", got)
	}
}

package lab

import (
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestForwardingRejectionDiagnostic(t *testing.T) {
	t.Setenv("INTUN_E2E_SSH", "embedded")
	s := Prepare(t, New(t, ""), nil)
	s.ServeForwarding(t, "remote")
	client, err := ssh.Dial("tcp", s.Address(), &ssh.ClientConfig{
		User:            s.User,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(s.identity)},
		HostKeyCallback: ssh.FixedHostKey(s.host.PublicKey()),
		Timeout:         3 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	// The peer must reject this direction before attempting a real dial.
	conn, err := client.DialContext(t.Context(), "tcp", "[::1]:12345")
	if err == nil {
		conn.Close()
		t.Fatal("unexpected direct-tcpip connection")
	}
	rejected, ok := errors.AsType[*ssh.OpenChannelError](err)
	if !ok || rejected.Reason != ssh.Prohibited {
		t.Fatalf("expected an SSH forwarding policy rejection, got %v", err)
	}
	msg := s.lastDiagnostic()
	if rejected.Message == "" || !strings.Contains(msg, rejected.Message) || !strings.Contains(msg, rejected.Reason.String()) {
		t.Fatalf("missing server rejection details: %q", msg)
	}
}

package probe

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"testing"
)

// HTTP6Server verifies the same endpoint without SSH or a proxy first.
// Binding ::1 alone does not establish that the host can connect to it.
func HTTP6Server(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		ipv6PreflightFailed(t, err)
	}
	addr := httpServer(t, l)
	if err := HTTP(addr, []byte("direct IPv6")); err != nil {
		ipv6PreflightFailed(t, err)
	}
	t.Log("direct IPv6 loopback HTTP passed; testing SOCKS5 through SSH")
	return addr
}

func ipv6PreflightFailed(t *testing.T, err error) {
	t.Helper()
	if code, ok := errors.AsType[syscall.Errno](err); ok {
		err = fmt.Errorf("%w (OS error %d)", err, code)
	}
	if canSkipIPv6(err) {
		t.Skipf("IPv6 loopback unavailable before SOCKS5; IPv6 forwarding not tested: %v", err)
	}
	t.Fatalf("direct IPv6 loopback failed before SOCKS5: %v", err)
}

// Only classify OS errors from the direct probe, never SOCKS replies, HTTP
// mismatches, timeouts, permission errors or refused connections.
func canSkipIPv6(err error) bool {
	if os.Getenv("INTUN_E2E_REQUIRE_IPV6") == "1" {
		return false
	}
	op, ok := errors.AsType[*net.OpError](err)
	if !ok || (op.Op != "listen" && op.Op != "dial") {
		return false
	}
	code, ok := errors.AsType[syscall.Errno](op.Err)
	return ok && unavailableIPv6Code(code)
}

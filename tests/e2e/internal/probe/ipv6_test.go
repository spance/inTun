package probe

import (
	"errors"
	"net"
	"net/url"
	"os"
	"syscall"
	"testing"
)

func directError(op string, code syscall.Errno) error {
	return &url.Error{Op: "Post", URL: "http://[::1]:12345/echo", Err: &net.OpError{
		Op: op, Net: "tcp", Err: os.NewSyscallError("socket", code),
	}}
}

func TestIPv6PreflightKeepsFailures(t *testing.T) {
	t.Setenv("INTUN_E2E_REQUIRE_IPV6", "")
	for _, err := range []error{
		errors.New("network unreachable"),
		directError("dial", syscall.ECONNREFUSED),
		directError("listen", syscall.EACCES),
		directError("listen", syscall.EADDRINUSE),
		directError("dial", syscall.ETIMEDOUT),
	} {
		if canSkipIPv6(err) {
			t.Errorf("must not skip: %v", err)
		}
	}
}

func checkUnavailable(t *testing.T, code syscall.Errno) {
	t.Helper()
	t.Setenv("INTUN_E2E_REQUIRE_IPV6", "")
	if !canSkipIPv6(directError("dial", code)) || !canSkipIPv6(directError("listen", code)) {
		t.Errorf("did not detect unavailable IPv6: %v", code)
	}
	if canSkipIPv6(directError("read", code)) {
		t.Errorf("unexpected skip after connect: %v", code)
	}
	t.Setenv("INTUN_E2E_REQUIRE_IPV6", "1")
	if canSkipIPv6(directError("dial", code)) {
		t.Errorf("strict acceptance skipped IPv6: %v", code)
	}
}

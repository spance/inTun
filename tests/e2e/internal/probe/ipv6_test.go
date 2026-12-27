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
	for _, err := range []error{
		errors.New("network unreachable"),
		directError("dial", syscall.ECONNREFUSED),
		directError("listen", syscall.EACCES),
		directError("listen", syscall.EADDRINUSE),
		directError("dial", syscall.ETIMEDOUT),
	} {
		if ipv6SkipReason(err, false) != "" {
			t.Errorf("must not skip: %v", err)
		}
	}
}

func checkUnavailable(t *testing.T, code syscall.Errno) {
	t.Helper()
	for _, op := range []string{"dial", "listen"} {
		err := directError(op, code)
		if ipv6SkipReason(err, false) != ipv6Unavailable {
			t.Errorf("did not detect unavailable IPv6: %v", err)
		}
		if ipv6SkipReason(err, true) != "" {
			t.Errorf("strict acceptance skipped %v", err)
		}
	}
	if ipv6SkipReason(directError("read", code), false) != "" {
		t.Errorf("unexpected skip after connect: %v", code)
	}
}

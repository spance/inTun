package probe

import (
	"net"
	"net/url"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

func TestIPv6Unavailable(t *testing.T) {
	checkUnavailable(t, windows.WSAEAFNOSUPPORT)
	checkUnavailable(t, windows.WSAENETUNREACH)
	checkUnavailable(t, windows.ERROR_NETWORK_UNREACHABLE)
	if ipv6SkipReason(directError("dial", windows.WSAECONNREFUSED), false) != "" {
		t.Fatal("refused connections must fail")
	}
}

func TestIPv6LoopbackConnectExDenied(t *testing.T) {
	for _, tc := range []struct {
		op, host, call, want string
	}{
		{"dial", "::1", "connectex", ipv6Blocked},
		{"listen", "::1", "connectex", ""},
		{"listen", "::1", "bind", ""},
		{"dial", "::1", "bind", ""},
		{"dial", "127.0.0.1", "connectex", ""},
		{"dial", "2001:db8::1", "connectex", ""},
	} {
		op := &net.OpError{
			Op:   tc.op,
			Net:  "tcp",
			Addr: &net.TCPAddr{IP: net.ParseIP(tc.host), Port: 12345},
			Err:  os.NewSyscallError(tc.call, windows.WSAEACCES),
		}
		err := &url.Error{Op: "Post", URL: "http://" + op.Addr.String() + "/echo", Err: op}
		if got := ipv6SkipReason(err, false); got != tc.want {
			t.Errorf("%v: got %q, want %q", err, got, tc.want)
		}
		if ipv6SkipReason(err, true) != "" {
			t.Errorf("strict acceptance skipped %v", err)
		}
	}
}

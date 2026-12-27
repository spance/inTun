package probe

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestIPv6Unavailable(t *testing.T) {
	checkUnavailable(t, windows.WSAEAFNOSUPPORT)
	checkUnavailable(t, windows.WSAENETUNREACH)
	checkUnavailable(t, windows.ERROR_NETWORK_UNREACHABLE)
	t.Setenv("INTUN_E2E_REQUIRE_IPV6", "")
	if canSkipIPv6(directError("dial", windows.WSAECONNREFUSED)) || canSkipIPv6(directError("listen", windows.WSAEACCES)) {
		t.Fatal("refused and denied connections must fail")
	}
}

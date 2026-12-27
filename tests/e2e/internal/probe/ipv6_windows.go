package probe

import (
	"errors"
	"net"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

const ipv6Blocked = "BLOCKED: Windows denied the direct IPv6 loopback connection (WSAEACCES)"

func localIPv6Issue(op *net.OpError, code syscall.Errno) string {
	switch code {
	case windows.WSAEAFNOSUPPORT, windows.WSAEPROTONOSUPPORT, windows.WSAEADDRNOTAVAIL,
		windows.WSAENETUNREACH, windows.WSAEHOSTUNREACH,
		windows.ERROR_NETWORK_UNREACHABLE, windows.ERROR_HOST_UNREACHABLE:
		return ipv6Unavailable
	case windows.WSAEACCES:
		// A host can permit listening on ::1 yet deny ConnectEx to that
		// listener. A bind denial or an unrelated access error must fail.
		addr, tcp := op.Addr.(*net.TCPAddr)
		call, ok := errors.AsType[*os.SyscallError](op.Err)
		if op.Op == "dial" && tcp && addr.IP.Equal(net.IPv6loopback) && ok && call.Syscall == "connectex" {
			return ipv6Blocked
		}
	}
	return ""
}

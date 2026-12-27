package probe

import (
	"syscall"

	"golang.org/x/sys/windows"
)

func unavailableIPv6Code(code syscall.Errno) bool {
	switch code {
	case windows.WSAEAFNOSUPPORT, windows.WSAEPROTONOSUPPORT, windows.WSAEADDRNOTAVAIL,
		windows.WSAENETUNREACH, windows.WSAEHOSTUNREACH,
		windows.ERROR_NETWORK_UNREACHABLE, windows.ERROR_HOST_UNREACHABLE:
		return true
	}
	return false
}

//go:build !windows

package probe

import "syscall"

func unavailableIPv6Code(code syscall.Errno) bool {
	switch code {
	case syscall.EAFNOSUPPORT, syscall.EPROTONOSUPPORT, syscall.EADDRNOTAVAIL,
		syscall.ENETUNREACH, syscall.EHOSTUNREACH:
		return true
	}
	return false
}

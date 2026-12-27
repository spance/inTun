//go:build !windows

package probe

import (
	"net"
	"syscall"
)

func localIPv6Issue(_ *net.OpError, code syscall.Errno) string {
	switch code {
	case syscall.EAFNOSUPPORT, syscall.EPROTONOSUPPORT, syscall.EADDRNOTAVAIL,
		syscall.ENETUNREACH, syscall.EHOSTUNREACH:
		return ipv6Unavailable
	}
	return ""
}

//go:build !windows

package probe

import (
	"syscall"
	"testing"
)

func TestIPv6Unavailable(t *testing.T) {
	checkUnavailable(t, syscall.EAFNOSUPPORT)
	checkUnavailable(t, syscall.ENETUNREACH)
}

package tunnels

import (
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
)

func formatTunnelAddr(addr string) string {
	if addr == "" {
		return "-"
	}
	normalized, err := session.ParseForwardAddress(addr, session.ForwardAddressOptions{AllowHost: true})
	if err != nil {
		return components.SafeInline(addr)
	}
	return normalized
}

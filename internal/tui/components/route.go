package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/theme"
)

func formatTunnelAddr(addr string) string {
	if addr == "" {
		return "-"
	}
	normalized, err := session.ParseForwardAddress(addr, session.ForwardAddressOptions{AllowHost: true})
	if err != nil {
		return SafeInline(addr)
	}
	return SafeInline(normalized)
}

type route struct {
	listen, side, target string
}

func routeFor(spec session.ForwardSpec) route {
	local, remote := formatTunnelAddr(spec.LocalAddr), formatTunnelAddr(spec.RemoteAddr)
	switch spec.Type {
	case session.Remote:
		return route{remote, "LOCAL", local}
	case session.Dynamic:
		return route{local, "SOCKS5", ""}
	default:
		return route{local, "REMOTE", remote}
	}
}

func endpointStyle(side string) lipgloss.Style {
	if strings.EqualFold(side, "remote") {
		return theme.RemoteStyle.Bold(true)
	}
	return theme.AccentStyle.Bold(true)
}

func addressText(address string, port lipgloss.Style) string {
	if i := strings.LastIndexByte(address, ':'); i >= 0 && i+1 < len(address) {
		return theme.MutedStyle.Render(address[:i+1]) + port.Render(address[i+1:])
	}
	return theme.MutedStyle.Render(address)
}

func (r route) destination() string {
	label := theme.MutedStyle.Render(" -> ") + endpointStyle(r.side).Render(r.side)
	if r.target != "" {
		label += " " + addressText(r.target, theme.SelectedStyle)
	}
	return label
}

func (r route) render() string {
	return addressText(r.listen, theme.SelectedStyle) + r.destination()
}

func tunnelTypeLabel(t session.TunnelType, protocol session.NetworkProtocol) string {
	if protocol == session.UDP {
		return "UDP " + strings.ToUpper(t.String())
	}
	return strings.ToUpper(t.String())
}

// InlineRouteWidth is the minimum width at which RouteLines guarantees a single line.
const InlineRouteWidth = 52

// RouteLines keeps the listener first in the wizard, details and compact grid.
// Fit the plain addresses before styling to keep both ports visible.
func RouteLines(spec session.ForwardSpec, width int) []string {
	label := tunnelTypeLabel(spec.Type, spec.Protocol)
	first := endpointStyle(spec.Type.String()).Render(label) + " "
	r := routeFor(spec)
	left := width - len(label) - 1
	room := left - 4 - len(r.side)
	if r.target != "" {
		room--
	}
	if lipgloss.Width(r.listen)+lipgloss.Width(r.target) > room {
		if width < InlineRouteWidth {
			r.target = TruncateMiddle(r.target, width-5-len(r.side))
			return []string{first + addressText(TruncateMiddle(r.listen, left), theme.SelectedStyle), r.destination()}
		}
		if r.target != "" {
			r.listen, r.target = FitEndpoints(r.listen, r.target, room)
		} else {
			r.listen = TruncateMiddle(r.listen, room)
		}
	}
	return []string{first + r.render()}
}

// RecentRoute uses the same side colors without repeating the type label.
func RecentRoute(spec session.ForwardSpec, width int) string {
	r := routeFor(spec)
	listen := endpointStyle(spec.Type.String())
	if r.target == "" {
		return addressText(TruncateMiddle(r.listen, width), listen)
	}
	left, right := FitEndpoints(r.listen, r.target, width-4)
	return addressText(left, listen) + theme.MutedStyle.Render(" -> ") + addressText(right, endpointStyle(r.side))
}

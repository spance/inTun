package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func (l *tunnelList) renderRow(t tunnel.Snapshot, width, height int, focused bool) string {
	border := colorRule
	if t.Status == tunnel.StatusError {
		border = colorDangerDim
	}
	if focused {
		border = colorAccent
		if t.Status == tunnel.StatusError {
			border = colorDanger
		}
	}
	style := lipgloss.NewStyle().Width(width).Border(uiBorder()).BorderForeground(border).Padding(0, 1)
	inner := width - style.GetHorizontalFrameSize()
	available := height - style.GetVerticalFrameSize()
	metrics := metricsFor(t, inner)
	// Wide terminals place rates over totals. Stack the same fields before
	// sacrificing either endpoint, a port, or the trailing RX column.
	wide := inner >= metricPairWidth+54
	routeWidth := inner
	if wide {
		routeWidth -= metricPairWidth + 2
	}
	lines := []string{tunnelHeading(t, metrics, inner, focused, wide)}
	route := routeLines(t, routeWidth)
	if wide {
		route[0] = splitLine(route[0], metrics.totals, inner)
	}
	lines = append(lines, route...)
	var detail []string
	if t.Status == tunnel.StatusError && t.Error != "" {
		for _, hint := range renderTunnelErrorHint(t, inner) {
			detail = append(detail, truncateANSI(hint, inner))
		}
	} else {
		detail = []string{renderTunnelFlowLine(t, l.history[t.ID], inner)}
	}
	if !wide {
		if rows := metrics.lines(inner); len(lines)+len(rows)+len(detail) <= available {
			lines = append(lines, rows...)
		} else if len(lines)+1+len(detail) <= available || (t.Status == tunnel.StatusRunning && len(lines) < available) {
			lines = append(lines, metrics.totals)
		}
	}
	lines = append(lines, detail...)
	return style.Render(strings.Join(lines[:min(len(lines), max(1, available))], "\n"))
}

func tunnelHeading(t tunnel.Snapshot, metrics tunnelMetrics, width int, focused, wide bool) string {
	badge := lipgloss.NewStyle().Foreground(statusColor(t.Status)).Bold(true).Padding(0, 1)
	if focused {
		badge = badge.Foreground(colorPanel).Background(statusColor(t.Status))
	}
	status := badge.Render(t.Status.String())
	right := status
	if wide {
		right = status + "  " + lipgloss.PlaceHorizontal(11, lipgloss.Right, metrics.latency) + "  " + metrics.rates
	} else if width >= 44 && metrics.latency != "" {
		right = metrics.latency + "  " + status
	}
	prefix := mutedStyle.Render(fmt.Sprintf("#%d ", t.ID))
	name := truncateMiddle(t.Name, width-lipgloss.Width(right)-lipgloss.Width(prefix)-1)
	return splitLine(prefix+selectedStyle.Render(name), right, width)
}

func routeLines(t tunnel.Snapshot, width int) []string {
	label := tunnelTypeLabel(t.Forward.Type, t.Forward.Protocol)
	first := endpointStyle(t.Forward.Type.String()).Render(label) + " "
	route := tunnelRouteText(t)
	if lipgloss.Width(first)+lipgloss.Width(route) <= width {
		return []string{first + renderTunnelRouteText(route)}
	}
	src, dest, _ := strings.Cut(route, " -> ")
	side, addr, hasAddr := strings.Cut(dest, " ")
	if width < 52 {
		target := mutedStyle.Render(" -> ") + endpointStyle(side).Render(side)
		if hasAddr {
			target += " " + truncateMiddle(addr, width-5-len(side))
		}
		return []string{
			first + truncateMiddle(src, width-lipgloss.Width(first)),
			target,
		}
	}
	room := width - lipgloss.Width(first) - 4 - len(side)
	if hasAddr {
		room--
		srcWidth := max(room-lipgloss.Width(addr), min(lipgloss.Width(src), room/2))
		src, addr = truncateMiddle(src, srcWidth), truncateMiddle(addr, room-srcWidth)
		dest = side + " " + addr
	} else {
		src = truncateMiddle(src, room)
	}
	return []string{first + renderTunnelRouteText(src+" -> "+dest)}
}

func endpointStyle(side string) lipgloss.Style {
	if strings.EqualFold(side, "remote") {
		return remoteStyle.Bold(true)
	}
	return accentStyle.Bold(true)
}

func tunnelRouteText(t tunnel.Snapshot) string {
	local := formatTunnelAddr(t.Forward.LocalAddr)
	remote := formatTunnelAddr(t.Forward.RemoteAddr)
	switch t.Forward.Type {
	case session.Local:
		return fmt.Sprintf("%s -> REMOTE %s", local, remote)
	case session.Remote:
		return fmt.Sprintf("%s -> LOCAL %s", remote, local)
	case session.Dynamic:
		return fmt.Sprintf("%s -> SOCKS5", local)
	default:
		return fmt.Sprintf("%s -> %s", local, remote)
	}
}

func renderTunnelRouteText(route string) string {
	listen, target, ok := strings.Cut(route, " -> ")
	if !ok {
		return route
	}
	side, address, hasAddress := strings.Cut(target, " ")
	line := listen + mutedStyle.Render(" -> ") + endpointStyle(side).Render(side)
	if hasAddress {
		line += " " + address
	}
	return line
}

func tunnelTypeLabel(t session.TunnelType, protocol session.NetworkProtocol) string {
	if protocol == session.UDP {
		return "UDP " + strings.ToUpper(t.String())
	}
	return strings.ToUpper(t.String())
}

func statusColor(status tunnel.Status) color.Color {
	switch status {
	case tunnel.StatusRunning:
		return colorSuccess
	case tunnel.StatusConnecting:
		return colorWarning
	case tunnel.StatusError:
		return colorDanger
	case tunnel.StatusStopped:
		return colorMuted
	default:
		return colorAccent
	}
}

func renderTunnelErrorHint(t tunnel.Snapshot, width int) []string {
	errMsg := t.Error
	code := session.FailureUnknown
	if t.Failure != nil {
		code = t.Failure.Code
	}
	switch code {
	case session.FailureSSHAuth:
		return []string{
			dangerStyle.Render("Authentication failed. Check SSH key:"),
			mutedStyle.Render("Ensure valid key in ~/.ssh/id_rsa or ~/.ssh/id_ed25519, or specify IdentityFile in ~/.ssh/config"),
		}
	case session.FailureSSHConnection:
		return []string{dangerStyle.Render("Connection failed:"), mutedStyle.Render(truncate(errMsg, width))}
	case session.FailureHostKeyNotCached:
		return []string{
			dangerStyle.Render("Host key not cached. Run manually:"),
			selectedStyle.Render(truncate(fmt.Sprintf("ssh %s@%s -p %s", t.Endpoint.User, t.Endpoint.Host, t.Endpoint.Port), width)),
		}
	case session.FailureSSHConnectionLost, session.FailureSSHKeepalive:
		detail := ""
		if t.Failure != nil {
			detail = strings.TrimSpace(t.Failure.Detail)
		}
		if detail == "" {
			return []string{dangerStyle.Render("SSH connection lost - press 'r' to reconnect")}
		}
		return []string{
			dangerStyle.Render("SSH connection lost - press 'r' to reconnect"),
			mutedStyle.Render(truncate(detail, width)),
		}
	case session.FailureUDPRelay:
		return []string{
			dangerStyle.Render("Remote UDP relay unavailable:"),
			mutedStyle.Render(truncate(errMsg, width)),
			mutedStyle.Render(truncate("Install a compatible intun binary on the remote host and ensure it is in PATH.", width)),
		}
	default:
		return []string{dangerStyle.Render(truncate("Error: "+errMsg, width))}
	}
}

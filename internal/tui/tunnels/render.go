package tunnels

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tunnel"
)

func (l *List) renderRow(t tunnel.Snapshot, width, height int, focused bool) string {
	border := theme.ColorIdleBorder
	if t.Status == tunnel.StatusError {
		border = theme.ColorDangerDim
	}
	if focused {
		border = theme.ColorAccent
		if t.Status == tunnel.StatusError {
			border = theme.ColorDanger
		}
	}
	style := lipgloss.NewStyle().Width(width).Border(theme.Border()).BorderForeground(border).Padding(0, 1)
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
	route := components.RouteLines(t.Forward, routeWidth)
	if wide {
		route[0] = components.SplitLine(route[0], metrics.totals, inner)
	}
	lines = append(lines, route...)
	var detail []string
	if t.Status == tunnel.StatusError && t.Error != "" {
		for _, hint := range renderTunnelErrorHint(t, inner) {
			detail = append(detail, components.TruncateANSI(hint, inner))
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
		badge = theme.Badge(statusColor(t.Status))
	}
	status := badge.Render(t.Status.String())
	right := status
	if wide {
		right = status + "  " + lipgloss.PlaceHorizontal(11, lipgloss.Right, metrics.latency) + "  " + metrics.rates
	} else if width >= 44 && metrics.latency != "" {
		right = metrics.latency + "  " + status
	}
	prefix := theme.MutedStyle.Render(fmt.Sprintf("#%d ", t.ID))
	name := components.TruncateMiddle(t.Name, width-lipgloss.Width(right)-lipgloss.Width(prefix)-1)
	nameStyle := theme.SelectedStyle
	if t.Status == tunnel.StatusStopped {
		nameStyle = theme.MutedStyle.Bold(focused)
	}
	return components.SplitLine(prefix+nameStyle.Render(name), right, width)
}

func statusColor(status tunnel.Status) color.Color {
	switch status {
	case tunnel.StatusRunning:
		return theme.ColorSuccess
	case tunnel.StatusConnecting:
		return theme.ColorWarning
	case tunnel.StatusError:
		return theme.ColorDanger
	case tunnel.StatusStopped:
		return theme.ColorMuted
	default:
		return theme.ColorAccent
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
			theme.DangerStyle.Render("Authentication failed. Check SSH key:"),
			theme.MutedStyle.Render("Ensure valid key in ~/.ssh/id_rsa or ~/.ssh/id_ed25519, or specify IdentityFile in ~/.ssh/config"),
		}
	case session.FailureSSHConnection:
		if t.Failure.Detail != "" {
			errMsg = t.Failure.Detail
		}
		return []string{theme.DangerStyle.Render(components.TruncateMiddle(errMsg, width))}
	case session.FailureHostKeyNotCached:
		return []string{
			theme.DangerStyle.Render("Host key not cached. Run manually:"),
			theme.SelectedStyle.Render(components.Truncate(fmt.Sprintf("ssh %s@%s -p %s", t.Endpoint.User, t.Endpoint.Host, t.Endpoint.Port), width)),
		}
	case session.FailureSSHConnectionLost, session.FailureSSHKeepalive:
		detail := ""
		if t.Failure != nil {
			detail = strings.TrimSpace(t.Failure.Detail)
		}
		if detail == "" {
			detail = "SSH connection lost"
		} else if code == session.FailureSSHConnectionLost {
			detail = "SSH connection lost: " + detail
		}
		return []string{theme.DangerStyle.Render(components.TruncateMiddle(detail, width))}
	case session.FailureUDPRelay:
		return []string{
			theme.DangerStyle.Render("Remote UDP relay unavailable:"),
			theme.MutedStyle.Render(components.Truncate(errMsg, width)),
			theme.MutedStyle.Render(components.Truncate("Install a compatible intun binary on the remote host and ensure it is in PATH.", width)),
		}
	default:
		return []string{theme.DangerStyle.Render(components.Truncate("Error: "+errMsg, width))}
	}
}

package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func (m Model) renderTunnelRow(t tunnel.Snapshot, width int, focused bool) string {
	status := t.Status.String()
	borderColor := colorSurface
	if t.Status == tunnel.StatusError {
		borderColor = colorDangerDim
	}
	if focused {
		borderColor = colorAccent
		if t.Status == tunnel.StatusError {
			borderColor = colorDanger
		}
	}
	rowTextStyle := lipgloss.NewStyle()
	rowMutedStyle := mutedStyle
	rowAccentStyle := accentStyle
	rowSelectedStyle := selectedStyle
	latency := "-"
	if t.LatencyKnown {
		latency = fmt.Sprintf("%dms", t.Latency.Milliseconds())
	}
	statusBadge := lipgloss.NewStyle().
		Foreground(colorPanel).
		Background(statusColor(t.Status)).
		Bold(true).
		Padding(0, 1).
		Render(status)
	textW := width - 4
	prefix := rowMutedStyle.Render(fmt.Sprintf("#%d ", t.ID))
	nameMax := max(1, textW-lipgloss.Width(statusBadge)-lipgloss.Width(prefix)-1)
	left := prefix + rowSelectedStyle.Render(truncate(t.Name, nameMax))
	right := statusBadge
	first := left + lipgloss.PlaceHorizontal(textW-lipgloss.Width(left), lipgloss.Right, right)
	uploadSpeed := formatSpeed(t.UploadSpeed, "↑")
	downloadSpeed := formatSpeed(t.DownloadSpeed, "↓")
	uploadTotal := formatTotal(t.UploadBytes, "TX")
	downloadTotal := formatTotal(t.DownloadBytes, "RX")
	metrics := fmt.Sprintf("%s %s  %s %s", uploadSpeed, downloadSpeed, uploadTotal, downloadTotal)
	secondRight := fmt.Sprintf("%s   %s", latency, metrics)
	rightWidth := lipgloss.Width(secondRight)
	maxRightWidth := max(12, textW-18)
	if rightWidth > maxRightWidth {
		secondRight = truncate(secondRight, maxRightWidth)
		rightWidth = lipgloss.Width(secondRight)
	}
	leftWidth := textW - rightWidth - 1
	if leftWidth < 12 {
		leftWidth = 12
	}
	route := tunnelRouteText(t)
	typeLabel := tunnelTypeLabel(t.Forward.Type, t.Forward.Protocol)
	routeWidth := leftWidth - lipgloss.Width(typeLabel) - 2
	if routeWidth < 1 {
		routeWidth = 1
	}
	secondLeft := rowAccentStyle.Render(typeLabel) + rowTextStyle.Render("  ") + renderTunnelRouteText(truncateMiddle(route, routeWidth))
	rightRendered := rowMutedStyle.Width(rightWidth).Render(secondRight)
	second := fitLine(secondLeft, leftWidth) + " " + rightRendered
	flow := renderTunnelFlowLine(t, m.trafficHist[t.ID], textW)
	lines := []string{first, second, flow}
	if t.Status == tunnel.StatusError && t.Error != "" {
		lines = append(lines, renderTunnelErrorHint(t, textW-2)...)
	}
	rowStyle := lipgloss.NewStyle().
		Width(width).
		Border(uiBorder()).
		BorderForeground(borderColor).
		Padding(0, 1)
	return rowStyle.Render(strings.Join(lines, "\n"))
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
	highlight := lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	var b strings.Builder
	for i := 0; i < len(route); {
		switch {
		case strings.HasPrefix(route[i:], "LOCAL"):
			b.WriteString(highlight.Render("LOCAL"))
			i += len("LOCAL")
		case strings.HasPrefix(route[i:], "REMOTE"):
			b.WriteString(highlight.Render("REMOTE"))
			i += len("REMOTE")
		case strings.HasPrefix(route[i:], "SOCKS5"):
			b.WriteString(highlight.Render("SOCKS5"))
			i += len("SOCKS5")
		default:
			b.WriteByte(route[i])
			i++
		}
	}
	return b.String()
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

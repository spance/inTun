package wizard

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

type typeItem struct {
	name, desc string
	t          session.TunnelType
	p          session.NetworkProtocol
}

func (m tunnelForm) contextLine(width int) string {
	name := m.Host.Name
	endpoint := hostAddress(m.Host)
	if name == "" || name == m.Host.Hostname {
		return " " + theme.SelectedStyle.Render(components.TruncateMiddle(endpoint, width-2))
	}
	lead := theme.SelectedStyle.Render(components.TruncateMiddle(name, width/2))
	return " " + lead + theme.MutedStyle.Render("  "+components.TruncateMiddle(endpoint, width-lipgloss.Width(lead)-4))
}

func (m tunnelForm) portView(width, height int) string {
	lines := []string{wizardTitle("Tunnel Ports", 2, width)}
	mode := m.Spec.Type.String() + " " + m.Spec.Protocol.String()
	fieldWidth := min(width, 80)
	if height >= compactHeight {
		lines = append(lines, m.contextLine(width), "")
	} else if height > 8 && m.Host.Name != "" {
		lines = append(lines, " "+theme.SelectedStyle.Render(components.TruncateMiddle(m.Host.Name, width-2)))
	}
	preview := components.RouteLines(m.previewSpec(), fieldWidth-2)
	for _, line := range preview {
		lines = append(lines, " "+line)
	}
	if len(preview) == 1 && (height >= compactHeight || fieldWidth < 54) {
		lines = append(lines, "")
	}
	if step, ok := m.currentTunnelInputStep(); ok {
		label := step.label
		if height < compactHeight {
			lines = append(lines, theme.AccentStyle.Render(" "+components.Truncate(label, width-2)),
				theme.SelectedStyle.Render(" "+components.TruncateMiddle(m.input, width-3))+theme.AccentStyle.Render("_"))
		} else {
			room := fieldWidth - len(mode) - 6
			if len(label) > room {
				label, _, _ = strings.Cut(label, " (")
			}
			head := components.SplitLine(theme.SelectedStyle.Render(components.Truncate(label, room)), theme.AccentStyle.Render(mode), fieldWidth-4)
			value := theme.ShortcutStyle.Render(components.TruncateMiddle(m.input, fieldWidth-5)) + theme.AccentStyle.Render("_")
			lines = append(lines, theme.Panel(fieldWidth, 4, true).Render(head+"\n"+value))
		}
	}
	return strings.Join(lines, "\n")
}

// Preview the committed field, the current edit and any pending prefill.
// Invalid or cleared edits never fall back to an earlier saved value.
func (m tunnelForm) previewSpec() session.ForwardSpec {
	spec := m.Spec
	saved, hasDefault := m.recentMapping(spec.Type, spec.Protocol)
	for i, step := range m.tunnelInputSteps() {
		if i < m.step {
			continue
		}
		value := m.input
		if i > m.step {
			if !hasDefault {
				continue
			}
			value = step.defaultValue(saved)
		}
		addr, err := session.ParseForwardAddress(value, session.ForwardAddressOptions{AllowHost: step.allowHost})
		if err != nil {
			addr = ""
		}
		if step.target == tunnelInputLocal {
			spec.LocalAddr = addr
		} else {
			spec.RemoteAddr = addr
		}
	}
	return spec
}

func tunnelTypeItems() []typeItem {
	return []typeItem{
		{name: "Local TCP (-L)", desc: "Forward a local TCP port to the remote host", t: session.Local, p: session.TCP},
		{name: "Local UDP", desc: "Relay local UDP datagrams through the remote intun agent", t: session.Local, p: session.UDP},
		{name: "Remote TCP (-R)", desc: "Forward a remote TCP port to this machine", t: session.Remote, p: session.TCP},
		{name: "Remote UDP", desc: "Expose a remote UDP port and relay it to this machine", t: session.Remote, p: session.UDP},
		{name: "Dynamic TCP (-D)", desc: "SOCKS5 TCP proxy on a local port", t: session.Dynamic, p: session.TCP},
	}
}

func (m tunnelForm) typeView(width, height int) string {
	items := tunnelTypeItems()
	visibleItems := selectListVisibleItems(height, typeListHeight)
	m.cursor.Fit(len(items), visibleItems)
	var b strings.Builder
	b.WriteString(wizardTitle("Select Tunnel Type", 1, width))
	b.WriteString("\n" + m.contextLine(width))
	b.WriteString("\n")
	end := min(len(items), m.cursor.Offset+visibleItems)
	for i := m.cursor.Offset; i < end; i++ {
		item := items[i]
		selected := i == m.cursor.Index
		b.WriteString(choiceRow(m.typeTitle(item, width-4, selected), item.desc, "", width, selected))
	}
	return b.String()
}

func (m tunnelForm) typeTitle(item typeItem, width int, selected bool) string {
	title := theme.SelectedStyle.Render(components.Truncate(item.name, width))
	const label = "Recent  "
	room := width - lipgloss.Width(title) - len(label) - 2
	recent, ok := m.recentMapping(item.t, item.p)
	if !ok || room < 22 { // Two nine-cell endpoints and a four-cell arrow.
		return title
	}
	tag := theme.MutedStyle
	if selected {
		tag = theme.AccentStyle
	}
	return components.SplitLine(title, tag.Render(label)+components.RecentRoute(recent, room), width)
}

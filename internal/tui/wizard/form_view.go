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
	if height >= compactHeight {
		lines = append(lines, m.contextLine(width), "")
	} else if m.Host.Name != "" {
		lines = append(lines, " "+theme.SelectedStyle.Render(components.TruncateMiddle(m.Host.Name, width-2)))
	}
	if m.step > 0 && m.Spec.LocalAddr != "" {
		lines = append(lines, theme.MutedStyle.Render(" "+components.TruncateMiddle("Local: "+m.Spec.LocalAddr, width-2)))
	}
	if step, ok := m.currentTunnelInputStep(); ok {
		label := step.label
		if height < compactHeight {
			lines = append(lines, theme.AccentStyle.Render(" "+components.Truncate(label, width-2)),
				theme.SelectedStyle.Render(" "+components.TruncateMiddle(m.input, width-3))+theme.AccentStyle.Render("_"))
		} else {
			fieldWidth := min(width, 80)
			head := components.SplitLine(theme.SelectedStyle.Render(components.Truncate(label, fieldWidth-len(mode)-8)), theme.AccentStyle.Render(mode), fieldWidth-4)
			value := theme.ShortcutStyle.Render(components.TruncateMiddle(m.input, fieldWidth-5)) + theme.AccentStyle.Render("_")
			lines = append(lines, theme.Panel(fieldWidth, 4, true).Render(head+"\n"+value))
		}
	}
	return strings.Join(lines, "\n")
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
		b.WriteString(choiceRow(m.typeTitle(item, width-4, selected), item.desc, width, selected))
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
	value := components.TruncateMiddle(recent.LocalAddr, room)
	if item.t != session.Dynamic {
		listen, target := recent.LocalAddr, recent.RemoteAddr
		if item.t == session.Remote {
			listen, target = target, listen
		}
		listen, target = components.FitEndpoints(listen, target, room-4)
		value = listen + " -> " + target
	}
	tag, address := theme.MutedStyle, theme.MutedStyle
	if selected {
		tag, address = theme.AccentStyle, theme.ShortcutStyle
	}
	return components.SplitLine(title, tag.Render(label)+address.Render(value), width)
}

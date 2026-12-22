package tui

import (
	"strings"

	"github.com/spance/intun/internal/session"
)

func (m Model) renderPortInput() string {
	var b strings.Builder
	width := renderWidth(m.width)
	title := "Tunnel Ports"
	if m.selectedProtocol == session.UDP {
		title += "  UDP"
	}
	b.WriteString(headerStyle.Render(title))
	b.WriteString("\n\n")

	if m.inputMode > 0 && m.localPort != "" {
		b.WriteString(mutedStyle.Render(truncateMiddle("Local: "+m.localPort, width)))
		b.WriteString("\n")
	}
	if step, ok := m.currentTunnelInputStep(); ok {
		b.WriteString(truncate(step.label, width))
		b.WriteString("\n")
		b.WriteString(truncateMiddle(m.portInput, width-1))
		b.WriteString(shortcutStyle.Render("_"))
	}
	b.WriteString("\n")
	return b.String()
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

func (m Model) renderTypeSelect() string {
	width := renderWidth(m.width)
	items := tunnelTypeItems()
	visibleItems := selectListVisibleItems(m.height, typeListHeight)
	m.typeScroll = clampScroll(m.typeCursor, m.typeScroll, visibleItems)
	var b strings.Builder
	b.WriteString(sectionTitleStyle.Render("Select Tunnel Type"))
	b.WriteString("\n")
	end := min(len(items), m.typeScroll+visibleItems)
	for i := m.typeScroll; i < end; i++ {
		item := items[i]
		row := item.name + "\n" + mutedStyle.Render(item.desc)
		if i == m.typeCursor {
			b.WriteString(listSelectedStyle.Width(width - 2).Render(row))
		} else {
			b.WriteString(listItemStyle.Width(width - 2).Render(row))
		}
		b.WriteString("\n")
	}
	return b.String()
}

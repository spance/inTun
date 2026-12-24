package tui

import (
	"strings"

	"github.com/spance/intun/internal/session"
)

type typeItem struct {
	name, desc string
	t          session.TunnelType
	p          session.NetworkProtocol
}

func (m tunnelForm) portView(width int) string {
	var b strings.Builder
	title := "Tunnel Ports"
	if m.spec.Protocol == session.UDP {
		title += "  UDP"
	}
	b.WriteString(headerStyle.Render(title))
	b.WriteString("\n\n")

	if m.step > 0 && m.spec.LocalAddr != "" {
		b.WriteString(mutedStyle.Render(truncateMiddle("Local: "+m.spec.LocalAddr, width)))
		b.WriteString("\n")
	}
	if step, ok := m.currentTunnelInputStep(); ok {
		b.WriteString(truncate(step.label, width))
		b.WriteString("\n")
		b.WriteString(truncateMiddle(m.input, width-1))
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

func (m tunnelForm) typeView(width, height int) string {
	items := tunnelTypeItems()
	visibleItems := selectListVisibleItems(height, typeListHeight)
	m.cursor.fit(len(items), visibleItems)
	var b strings.Builder
	b.WriteString(sectionTitleStyle.Render("Select Tunnel Type"))
	b.WriteString("\n")
	end := min(len(items), m.cursor.offset+visibleItems)
	for i := m.cursor.offset; i < end; i++ {
		item := items[i]
		row := truncate(item.name, width-4) + "\n" + mutedStyle.Render(truncate(item.desc, width-4))
		if i == m.cursor.index {
			b.WriteString(listSelectedStyle.Width(width - 2).Render(row))
		} else {
			b.WriteString(listItemStyle.Width(width - 2).Render(row))
		}
		b.WriteString("\n")
	}
	return b.String()
}

package tui

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/spance/intun/internal/session"
)

type typeItem struct {
	name, desc string
	t          session.TunnelType
	p          session.NetworkProtocol
}

func (m tunnelForm) contextLine(width int) string {
	name := m.host.Name
	if name == "" {
		name = m.host.Hostname
	}
	endpoint := m.host.User + "@" + m.host.Hostname + ":" + m.host.Port
	if m.host.Hostname == "" {
		endpoint = ""
	}
	lead := selectedStyle.Render(truncateMiddle(name, width/2))
	return " " + lead + mutedStyle.Render("  "+truncateMiddle(endpoint, width-lipgloss.Width(lead)-4))
}

func (m tunnelForm) portView(width, height int) string {
	lines := []string{wizardTitle("Tunnel Ports", 2, width)}
	mode := m.spec.Type.String() + " " + m.spec.Protocol.String()
	if height >= compactHeight {
		lines = append(lines, m.contextLine(width), "")
	} else if m.host.Name != "" {
		lines = append(lines, " "+selectedStyle.Render(truncateMiddle(m.host.Name, width-2)))
	}
	if m.step > 0 && m.spec.LocalAddr != "" {
		lines = append(lines, mutedStyle.Render(" "+truncateMiddle("Local: "+m.spec.LocalAddr, width-2)))
	}
	if step, ok := m.currentTunnelInputStep(); ok {
		label := step.label
		if height < compactHeight {
			lines = append(lines, accentStyle.Render(" "+truncate(label, width-2)),
				selectedStyle.Render(" "+truncateMiddle(m.input, width-3))+accentStyle.Render("_"))
		} else {
			fieldWidth := min(width, 80)
			head := splitLine(selectedStyle.Render(truncate(label, fieldWidth-len(mode)-8)), accentStyle.Render(mode), fieldWidth-4)
			value := shortcutStyle.Render(truncateMiddle(m.input, fieldWidth-5)) + accentStyle.Render("_")
			lines = append(lines, panelStyle(fieldWidth, 4, true).Render(head+"\n"+value))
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
	m.cursor.fit(len(items), visibleItems)
	var b strings.Builder
	b.WriteString(wizardTitle("Select Tunnel Type", 1, width))
	b.WriteString("\n" + m.contextLine(width))
	b.WriteString("\n")
	end := min(len(items), m.cursor.offset+visibleItems)
	for i := m.cursor.offset; i < end; i++ {
		item := items[i]
		title := selectedStyle.Render(truncate(item.name, width-4))
		for _, recent := range m.defaults {
			if recent.Type == item.t && recent.Protocol == item.p && width >= 52 {
				value := recent.LocalAddr
				if item.t == session.Local {
					value += " -> " + recent.RemoteAddr
				} else if item.t == session.Remote {
					value = recent.RemoteAddr + " -> " + value
				}
				last := "Recent  " + truncateMiddle(value, width-14-lipgloss.Width(title))
				title = splitLine(title, mutedStyle.Render(last), width-4)
				break
			}
		}
		row := title + "\n" + mutedStyle.Render(truncate(item.desc, width-4))
		if i == m.cursor.index {
			b.WriteString(listSelectedStyle.Width(width - 2).Render(row))
		} else {
			b.WriteString(listItemStyle.Width(width - 2).Render(row))
		}
		b.WriteString("\n")
	}
	return b.String()
}

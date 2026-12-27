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
	if name == "" {
		name = m.Host.Hostname
	}
	endpoint := m.Host.User + "@" + m.Host.Hostname + ":" + m.Host.Port
	if m.Host.Hostname == "" {
		endpoint = ""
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
		title := theme.SelectedStyle.Render(components.Truncate(item.name, width-4))
		for _, recent := range m.defaults {
			if recent.Type == item.t && recent.Protocol == item.p && width >= 52 {
				value := recent.LocalAddr
				if item.t == session.Local {
					value += " -> " + recent.RemoteAddr
				} else if item.t == session.Remote {
					value = recent.RemoteAddr + " -> " + value
				}
				last := "Recent  " + components.TruncateMiddle(value, width-14-lipgloss.Width(title))
				title = components.SplitLine(title, theme.MutedStyle.Render(last), width-4)
				break
			}
		}
		row := title + "\n" + theme.MutedStyle.Render(components.Truncate(item.desc, width-4))
		if i == m.cursor.Index {
			b.WriteString(theme.ListSelectedStyle.Width(width - 2).Render(row))
		} else {
			b.WriteString(theme.ListItemStyle.Width(width - 2).Render(row))
		}
		b.WriteString("\n")
	}
	return b.String()
}

package wizard

import (
	"fmt"
	"net"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

func (m hostPicker) view(width, height int) string {
	visibleItems := hostSelectVisibleItems(height)
	hosts := m.matches
	m.cursor.Fit(len(hosts), visibleItems)

	var b strings.Builder
	title := "Select Host"
	if len(hosts) > 0 {
		end := min(len(hosts), m.cursor.Offset+visibleItems)
		title = fmt.Sprintf("Select Host  %d-%d/%d", m.cursor.Offset+1, end, len(hosts))
	}
	b.WriteString(wizardTitle(title, 0, width))
	b.WriteString("\n")
	if m.filtering {
		b.WriteString(m.filter.View())
		b.WriteString("\n")
	}
	if len(hosts) == 0 {
		empty := "No matching hosts"
		if len(m.hosts) == 0 {
			empty = "No SSH config hosts. Press m to enter one manually."
		}
		if height < compactHeight {
			b.WriteString(theme.MutedStyle.Render(components.Truncate(empty, width)))
		} else {
			b.WriteString(theme.Panel(width-2, 5, false).Render(theme.MutedStyle.Render(empty)))
		}
		b.WriteString("\n")
		return b.String()
	}
	end := min(len(hosts), m.cursor.Offset+visibleItems)
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	for i := m.cursor.Offset; i < end; i++ {
		h := hosts[i]
		name := h.Name
		if name == "" {
			name = h.Hostname
		}
		title := renderHostTitle(name, h.Labels, query, width-4)
		b.WriteString(choiceRow(title, hostAddress(h), query, width, i == m.cursor.Index))
	}
	return b.String()
}

func hostAddress(h config.Host) string {
	if h.Hostname == "" {
		return ""
	}
	addr := h.Hostname
	if h.Port != "" {
		addr = net.JoinHostPort(strings.Trim(h.Hostname, "[]"), h.Port)
	}
	if h.User != "" {
		addr = h.User + "@" + addr
	}
	return addr
}

func (m hostPicker) manualView(width, height int) string {
	title := wizardTitle("Connect to SSH Host", 0, width)
	input := m.manual.View()
	if height < compactHeight {
		return title + "\n" + input + "\n"
	}
	examples := "Examples: admin@example.com · admin@example.com:2222 · admin@[2001:db8::1]:22"
	if lipgloss.Width(examples) > width-6 {
		examples = "admin@example.com:2222"
	}
	body := input + "\n\n" + theme.MutedStyle.Render(examples)
	return title + "\n\n" + theme.Panel(width-2, 5, true).Render(body) + "\n"
}

func wizardTitle(title string, current, width int) string {
	left := theme.SectionTitleStyle.Render(components.Truncate(title, width-2))
	steps := []string{"1 Host", "2 Type", "3 Ports"}
	for i, label := range steps {
		switch {
		case i < current:
			steps[i] = theme.SuccessStyle.Render(" " + label + " ")
		case i == current:
			steps[i] = theme.Badge(theme.ColorAccent).Render(label)
		default:
			steps[i] = theme.MutedStyle.Render(" " + label + " ")
		}
	}
	right := strings.Join(steps, theme.LineStyle.Render("/"))
	if lipgloss.Width(left)+lipgloss.Width(right)+4 > width {
		return left
	}
	return components.SplitLine(left, right, width)
}

func renderHostTitle(name string, labels []string, query string, width int) string {
	if len(labels) == 0 {
		return highlight(components.Truncate(name, width), query, theme.SelectedStyle)
	}
	var tags strings.Builder
	remaining := width / 2
	for _, label := range labels {
		available := remaining - theme.LabelPillStyle.GetHorizontalFrameSize()
		if available < 1 {
			break
		}
		value := components.Truncate(label, available)
		tag := theme.LabelPillStyle.Render(value)
		if query != "" && strings.Contains(strings.ToLower(value), query) {
			base := theme.LabelPillStyle.Padding(0).Margin(0)
			tag = base.Render(" ") + highlightWith(value, query, base, base.Underline(true)) + base.Render(" ") + " "
		}
		tags.WriteString(tag)
		remaining -= lipgloss.Width(tag)
	}
	return highlight(components.Truncate(name, width-lipgloss.Width(tags.String())-2), query, theme.SelectedStyle) + "  " + tags.String()
}

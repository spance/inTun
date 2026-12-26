package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m hostPicker) view(width, height int) string {
	visibleItems := hostSelectVisibleItems(height)
	hosts := m.matches
	m.cursor.fit(len(hosts), visibleItems)

	var b strings.Builder
	title := "Select Host"
	if len(hosts) > 0 {
		end := min(len(hosts), m.cursor.offset+visibleItems)
		title = fmt.Sprintf("Select Host  %d-%d/%d", m.cursor.offset+1, end, len(hosts))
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
			b.WriteString(mutedStyle.Render(truncate(empty, width)))
		} else {
			b.WriteString(panelStyle(width-2, 5, false).Render(mutedStyle.Render(empty)))
		}
		b.WriteString("\n")
		return b.String()
	}
	end := min(len(hosts), m.cursor.offset+visibleItems)
	for i := m.cursor.offset; i < end; i++ {
		h := hosts[i]
		name := h.Name
		if name == "" {
			name = h.Hostname
		}
		desc := fmt.Sprintf("%s@%s:%s", h.User, h.Hostname, h.Port)
		row := renderHostTitle(name, h.Labels, width-4) + "\n" + mutedStyle.Render(truncate(desc, width-4))
		if i == m.cursor.index {
			b.WriteString(listSelectedStyle.Width(width - 2).Render(row))
		} else {
			b.WriteString(listItemStyle.Width(width - 2).Render(row))
		}
		b.WriteString("\n")
	}
	return b.String()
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
	body := input + "\n\n" + mutedStyle.Render(examples)
	return title + "\n\n" + panelStyle(width-2, 5, true).Render(body) + "\n"
}

func wizardTitle(title string, current, width int) string {
	left := sectionTitleStyle.Render(truncate(title, width-2))
	steps := []string{"1 Host", "2 Type", "3 Ports"}
	for i, label := range steps {
		if i == current {
			steps[i] = accentStyle.Bold(true).Render(label)
		} else {
			steps[i] = mutedStyle.Render(label)
		}
	}
	right := strings.Join(steps, lineStyle.Render(" / ")) + " "
	if lipgloss.Width(left)+lipgloss.Width(right)+4 > width {
		return left
	}
	return splitLine(left, right, width)
}

func renderHostTitle(name string, labels []string, width int) string {
	if len(labels) == 0 {
		return selectedStyle.Render(truncate(name, width))
	}
	var tags strings.Builder
	remaining := width / 2
	for _, label := range labels {
		available := remaining - labelPillStyle.GetHorizontalFrameSize()
		if available < 1 {
			break
		}
		tag := labelPillStyle.Render(truncate(label, available))
		tags.WriteString(tag)
		remaining -= lipgloss.Width(tag)
	}
	return selectedStyle.Render(truncate(name, width-lipgloss.Width(tags.String())-2)) + "  " + tags.String()
}

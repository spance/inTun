package browser

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

// Each panel uses one grid for the header, parent and all entries. Missing
// metadata leaves a blank cell rather than changing the filename budget.
type fileColumns struct {
	name, mode, size, modified int
}

func columnsFor(width int) fileColumns {
	c := fileColumns{size: min(11, max(0, width-5))}
	if width >= 45 {
		c.modified = 11
	}
	if width >= 60 {
		c.mode = 10
	}
	c.name = width
	for _, w := range []int{c.mode, c.size, c.modified} {
		if w != 0 {
			c.name -= w + 1
		}
	}
	return c
}

func (c fileColumns) header() string {
	return theme.EyebrowStyle.Render("  " + components.FitLine("Name", c.name) + c.cells("Mode", "Size", "Modified"))
}

func (c fileColumns) cells(mode, size, modified string) string {
	var b strings.Builder
	if c.mode > 0 {
		b.WriteString(" " + components.FitLine(mode, c.mode))
	}
	if c.size > 0 {
		value := components.Truncate(size, c.size)
		b.WriteString(strings.Repeat(" ", 1+c.size-lipgloss.Width(value)) + value)
	}
	if c.modified > 0 {
		b.WriteString(strings.Repeat(" ", 1+c.modified-len(modified)) + modified)
	}
	return b.String()
}

func (entry sftpEntryView) displayName(width int) string {
	if dot := strings.LastIndexByte(entry.name, '.'); !entry.isDir && dot > 0 {
		return components.TruncateSuffix(entry.name, width, lipgloss.Width(entry.name[dot:]))
	}
	return components.TruncateMiddle(entry.name, width)
}

func (c fileColumns) row(entry sftpEntryView, selected, focused bool) string {
	name := components.FitLine(entry.displayName(c.name), c.name)
	meta := c.cells(entry.perm, entry.meta, entry.modified)
	if selected && focused {
		return theme.FocusStyle.Render("› " + name + meta)
	}
	style := theme.ShortcutStyle
	switch {
	case entry.isDir:
		style = theme.DirStyle.Bold(true)
	case entry.executable:
		style = theme.SuccessStyle
	case entry.kind == "symbolic link":
		style = theme.RemoteStyle
	case entry.kind == "named pipe" || entry.kind == "socket" || entry.kind == "device file":
		style = theme.WarningStyle
	}
	if !focused {
		style = style.Faint(true)
	}
	return "  " + style.Render(name) + theme.MutedStyle.Render(meta)
}

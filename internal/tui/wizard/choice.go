package wizard

import (
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

// Reserve the cursor gutter even on inactive rows. The blank separator
// belongs outside the two-line highlight.
func choiceRow(title, detail string, width int, selected bool) string {
	marker, description := "   ", theme.MutedStyle
	if selected {
		marker, description = theme.AccentStyle.Bold(true).Render(" › "), theme.ShortcutStyle
	}
	row := marker + title + "\n   " + description.Render(components.Truncate(detail, width-4))
	if selected {
		row = components.Surface(row, width, theme.ColorPanelHi)
	}
	return "\n" + row + "\n"
}

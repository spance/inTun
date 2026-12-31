package wizard

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

// Reserve the cursor gutter even on inactive rows. The blank separator
// belongs outside the two-line highlight.
func choiceRow(title, detail, query string, width int, selected bool) string {
	marker, description := "   ", theme.MutedStyle
	if selected {
		marker, description = theme.CursorStyle.Render(" › "), theme.ShortcutStyle
	}
	row := marker + title + "\n   " + highlight(components.Truncate(detail, width-4), query, description)
	if selected {
		row = components.Surface(row, width, theme.ColorPanelHi)
	}
	return "\n" + row + "\n"
}

func highlight(value, query string, style lipgloss.Style) string {
	return highlightWith(value, query, style, theme.CursorStyle.Underline(true))
}

// Case folding may change byte lengths. Locate matches in the folded text
// but render rune ranges from the original, already clipped field.
func highlightWith(value, query string, style, match lipgloss.Style) string {
	if query == "" {
		return style.Render(value)
	}
	folded := strings.ToLower(value)
	if !strings.Contains(folded, query) {
		return style.Render(value)
	}
	var out strings.Builder
	runes := []rune(value)
	size := utf8.RuneCountInString(query)
	for {
		before, rest, found := strings.Cut(folded, query)
		if !found {
			out.WriteString(style.Render(string(runes)))
			return out.String()
		}
		pos := utf8.RuneCountInString(before)
		out.WriteString(style.Render(string(runes[:pos])))
		out.WriteString(match.Render(string(runes[pos : pos+size])))
		runes, folded = runes[pos+size:], rest
	}
}

package components

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	DefaultWidth  = 120
	DefaultHeight = 30
)

// Truncate sanitizes untrusted text and clips it to a terminal cell budget.
func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	s = SafeInline(s)
	if ansi.StringWidthWc(s) <= max {
		return s
	}
	if max <= 3 {
		return ansi.TruncateWc(s, max, "")
	}
	return ansi.TruncateWc(s, max, "...")
}

// TruncateMiddle keeps both ends of a path or endpoint when space is tight.
func TruncateMiddle(s string, max int) string {
	return truncateMiddle(s, max, 0)
}

// TruncateSuffix protects a meaningful suffix (for example a file extension)
// while still reserving a recognizable prefix on narrow terminals.
func TruncateSuffix(s string, width, suffix int) string {
	return truncateMiddle(s, width, min(suffix, max(0, width-5)))
}

// FitEndpoints shares a cell budget between two addresses, preserving up to
// six trailing cells (a colon and a five-digit port) on each side.
func FitEndpoints(listen, target string, width int) (string, string) {
	left := max(width-lipgloss.Width(target), min(lipgloss.Width(listen), width/2))
	return truncateMiddle(listen, left, 6), truncateMiddle(target, width-left, 6)
}

func truncateMiddle(s string, limit, minTail int) string {
	if limit <= 0 {
		return ""
	}
	s = SafeInline(s)
	width := ansi.StringWidthWc(s)
	if width <= limit {
		return s
	}
	if limit <= 3 {
		return ansi.TruncateWc(s, limit, "")
	}
	space := limit - 3
	left := min(space/2, max(0, space-minTail))
	right := space - left
	head := ansi.TruncateWc(s, left, "")
	tail := ansi.TruncateLeftWc(s, width-right, "")
	// Truncating from the left can retain a wide character crossing the boundary.
	if ansi.StringWidthWc(tail) > right {
		first, _ := ansi.FirstGraphemeCluster(tail, ansi.WcWidth)
		tail = tail[len(first):]
	}
	return head + "..." + tail
}

// RenderWidth supplies the initial width before a size event arrives.
func RenderWidth(width int) int {
	if width <= 0 {
		return DefaultWidth
	}
	return max(1, width)
}

// RenderHeight supplies the initial height before a size event arrives.
func RenderHeight(height int) int {
	if height <= 0 {
		return DefaultHeight
	}
	return height
}

// FitLine clips and pads styled text to exactly width cells.
func FitLine(line string, width int) string {
	if width < 1 {
		return ""
	}
	if lipgloss.Width(line) > width {
		line = TruncateANSI(line, width)
	}
	padding := width - lipgloss.Width(line)
	if padding > 0 {
		line += strings.Repeat(" ", padding)
	}
	return line
}

// Anchor a complete trailing field before fitting the flexible leading text.
func SplitLine(left, right string, width int) string {
	if lipgloss.Width(right) > width {
		return FitLine(left, width)
	}
	return FitLine(left, width-lipgloss.Width(right)) + right
}

// TruncateANSI clips already styled content without counting escape sequences.
func TruncateANSI(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= max {
		return s
	}
	if max > 3 {
		return ansi.TruncateWc(s, max, "...")
	}
	return ansi.TruncateWc(s, max, "")
}

// ScaledBytes keeps the KB/MB boundary identical for inline and column layouts.
func ScaledBytes(b int64) (float64, string) {
	const KB = 1024
	const MB = KB * 1024

	if b >= MB {
		return float64(b) / MB, "MB"
	}
	return float64(b) / KB, "KB"
}

// FormatBytes formats tunnel totals with two decimal places.
func FormatBytes(b int64) string {
	n, unit := ScaledBytes(b)
	return fmt.Sprintf("%.2f %s", n, unit)
}

// BytesWithin reduces precision to keep the unit visible in a narrow column.
func BytesWithin(value int64, cells int) string {
	text := FormatBytes(value)
	if len(text) <= cells {
		return text
	}
	text = strings.ReplaceAll(text, " ", "")
	if len(text) <= cells {
		return text
	}
	mb := float64(value) / (1024 * 1024)
	if text = fmt.Sprintf("%.3gMB", mb); len(text) <= cells {
		return text
	}
	return fmt.Sprintf("%.0eMB", mb)
}

// FormatTransferSpeed formats the current SFTP payload rate.
func FormatTransferSpeed(bytesPerSec int64) string {
	n, unit := ScaledBytes(bytesPerSec)
	return fmt.Sprintf("%.1f%s/s", n, unit)
}

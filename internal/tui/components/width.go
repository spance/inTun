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
	if max <= 0 {
		return ""
	}
	s = SafeInline(s)
	width := ansi.StringWidthWc(s)
	if width <= max {
		return s
	}
	if max <= 3 {
		return ansi.TruncateWc(s, max, "")
	}
	left := (max - 3) / 2
	right := max - 3 - left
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

// FormatBytes formats tunnel totals with two decimal places.
func FormatBytes(b int64) string {
	const KB = 1024
	const MB = KB * 1024

	if b >= MB {
		return fmt.Sprintf("%.2f MB", float64(b)/float64(MB))
	}
	return fmt.Sprintf("%.2f KB", float64(b)/float64(KB))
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
	if bytesPerSec >= 1024*1024 {
		return fmt.Sprintf("%.1fMB/s", float64(bytesPerSec)/(1024*1024))
	}
	return fmt.Sprintf("%.1fKB/s", float64(bytesPerSec)/1024)
}

package browser

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

type sftpEntryView struct {
	name       string
	perm       string
	meta       string
	modified   string
	kind       string
	isDir      bool
	executable bool
}

func sftpEntryViewAt(files []sftp.FileEntry, index int) (sftpEntryView, bool) {
	if index == 0 {
		return sftpEntryView{name: "../", kind: "parent", isDir: true}, true
	}
	idx := index - 1
	if idx < 0 || idx >= len(files) {
		return sftpEntryView{}, false
	}
	entry := files[idx]
	name := components.SafeInline(entry.Name)
	if entry.IsDir {
		name += "/"
	}
	return sftpEntryView{
		name:       name,
		perm:       sftpEntryPerm(entry),
		meta:       sftpEntryMeta(entry),
		modified:   formatSFTPModTime(entry.ModTime),
		kind:       sftp.FileEntryKind(entry),
		isDir:      entry.IsDir,
		executable: !entry.IsDir && entry.Mode.IsRegular() && entry.Mode.Perm()&0111 != 0,
	}, true
}

func renderSFTPSelectedDetail(side Side, dir string, files []sftp.FileEntry, cursor, width int) string {
	panel := side.tone().Bold(true).Render(side.label())
	entry, ok := sftpEntryViewAt(files, cursor)
	if !ok {
		return components.FitLine(panel+theme.MutedStyle.Render(" selected  -"), width)
	}
	if cursor == 0 {
		lead := panel + theme.MutedStyle.Render("  parent  ")
		line := lead + theme.ShortcutStyle.Render(components.TruncateMiddle(side.Parent(dir), width-lipgloss.Width(lead)))
		return components.FitLine(line, width)
	}

	parts := []string{entry.kind}
	if entry.perm != "" {
		parts = append(parts, entry.perm)
	}
	if entry.meta != "" && !entry.isDir {
		parts = append(parts, entry.meta)
	}
	if entry.modified != "" {
		parts = append(parts, entry.modified)
	}
	lead := panel + theme.MutedStyle.Render("  selected  ")
	end := theme.MutedStyle.Render("  " + strings.Join(parts, "  "))
	if lipgloss.Width(lead)+lipgloss.Width(end)+14 > width {
		end = ""
	}
	room := width - lipgloss.Width(lead) - lipgloss.Width(end)
	return components.SplitLine(lead+theme.SelectedStyle.Render(entry.displayName(room)), end, width)
}

func sftpEntryPerm(entry sftp.FileEntry) string {
	if entry.Mode == 0 {
		return ""
	}
	return entry.Mode.String()
}

func sftpEntryMeta(entry sftp.FileEntry) string {
	if entry.IsDir {
		return "DIR"
	}
	if entry.Mode.IsRegular() {
		return components.BytesWithin(entry.Size, 11)
	}
	switch sftp.FileEntryKind(entry) {
	case "symbolic link":
		return "LINK"
	case "socket":
		return "SOCK"
	case "device file":
		return "DEV"
	case "named pipe":
		return "PIPE"
	case "irregular file":
		return "IRREG"
	default:
		return "OTHER"
	}
}

func formatSFTPModTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("01-02 15:04")
}

func sftpPanelRangeLabel(fileCount, scroll, visible int) string {
	if fileCount+1 <= visible || (scroll == 0 && visible == 1) {
		return components.Quantity(fileCount, "item")
	}
	start := scroll
	if start < 1 {
		start = 1
	}
	if start > fileCount {
		start = fileCount
	}
	end := scroll + visible - 1
	if end < start {
		end = start
	}
	if end > fileCount {
		end = fileCount
	}
	return fmt.Sprintf("%d-%d / %s", start, end, components.Quantity(fileCount, "item"))
}

func renderSFTPScrollMarker(row, visible, total, scroll int, style lipgloss.Style) string {
	if visible <= 0 || total <= visible {
		return " "
	}
	trackHeight := visible * visible / total
	if trackHeight < 1 {
		trackHeight = 1
	}
	if trackHeight > visible {
		trackHeight = visible
	}
	maxScroll := total - visible
	trackTop := 0
	if maxScroll > 0 {
		trackTop = scroll * (visible - trackHeight) / maxScroll
	}
	active := row >= trackTop && row < trackTop+trackHeight
	if active {
		return style.Render("┃")
	}
	return lipgloss.NewStyle().Foreground(theme.ColorSurface).Render("│")
}

func formatSFTPBreadcrumb(path string, width int) string {
	if width <= 0 {
		return ""
	}
	path = components.SafeInline(path)
	if path == "" {
		return "-"
	}
	if path == "/" {
		return "/"
	}
	parts := strings.FieldsFunc(path, func(r rune) bool {
		return r == '/' || r == '\\'
	})
	if len(parts) == 0 {
		return components.TruncateMiddle(path, width)
	}
	root := ""
	if strings.HasPrefix(path, "/") {
		root = "/ "
	}
	breadcrumb := root + strings.Join(parts, " / ")
	if lipgloss.Width(breadcrumb) <= width {
		return breadcrumb
	}
	if len(parts) <= 2 {
		return components.TruncateMiddle(breadcrumb, width)
	}
	tail := strings.Join(parts[len(parts)-2:], " / ")
	short := root + "... / " + tail
	if lipgloss.Width(short) <= width {
		return short
	}
	return components.TruncateMiddle(short, width)
}

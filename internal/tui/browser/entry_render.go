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
	name     string
	perm     string
	meta     string
	modified string
	kind     string
	isDir    bool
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
		name:     name,
		perm:     sftpEntryPerm(entry),
		meta:     sftpEntryMeta(entry),
		modified: formatSFTPModTime(entry.ModTime),
		kind:     sftp.FileEntryKind(entry),
		isDir:    entry.IsDir,
	}, true
}

func renderSFTPSelectedDetail(panel, dir string, files []sftp.FileEntry, cursor, width int) string {
	entry, ok := sftpEntryViewAt(files, cursor)
	if !ok {
		return components.FitLine(theme.MutedStyle.Render(panel+" selected  -"), width)
	}
	if cursor == 0 {
		line := theme.AccentStyle.Render(panel) +
			theme.MutedStyle.Render("  parent  ") +
			theme.ShortcutStyle.Render(components.TruncateMiddle(dir, max(8, width-22))) +
			theme.MutedStyle.Render("  Enter open")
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
	lead := theme.AccentStyle.Render(panel) + theme.MutedStyle.Render("  selected  ")
	end := theme.MutedStyle.Render("  " + strings.Join(parts, "  "))
	if lipgloss.Width(lead)+lipgloss.Width(end)+14 > width {
		end = ""
	}
	room := width - lipgloss.Width(lead) - lipgloss.Width(end)
	return components.SplitLine(lead+theme.SelectedStyle.Render(components.TruncateMiddle(entry.name, room)), end, width)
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
	if fileCount <= 0 {
		return "0/0"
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
	return fmt.Sprintf("%d-%d/%d", start, end, fileCount)
}

func renderSFTPScrollMarker(row, visible, total, scroll int, focused bool) string {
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
		style := theme.AccentStyle
		if !focused {
			style = theme.MutedStyle
		}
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

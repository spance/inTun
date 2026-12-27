package browser

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

// DrawerKind identifies the editor or viewer; zero means closed.
type DrawerKind int

const (
	_ DrawerKind = iota
	Rename
	Preview
)

// Drawer holds a rename draft or a scrollable file preview.
type Drawer struct {
	Kind   DrawerKind
	Text   string
	Offset int
}

func (p Frame) renderDrawers(b *strings.Builder, width int, layout Layout) {
	inner := width - 4
	write := func(body string, height int, focused bool) {
		b.WriteString(theme.Panel(width, height, focused).Render(body))
		b.WriteByte('\n')
	}
	switch p.Drawer.Kind {
	case Rename:
		const label = "Rename: "
		value := components.TruncateMiddle(p.Drawer.Text, inner-len(label)-1)
		write(theme.WarningStyle.Render(label+value+"_"), sftpRenameDrawerRows, true)
	case Preview:
		write(p.renderSFTPPreview(inner, layout.PreviewRows), layout.PreviewRows+sftpPreviewFrameRows, true)
	}
	if p.Transferring {
		write(p.renderSFTPProgress(inner), sftpTransferDrawerRows, false)
	}
	if layout.loading {
		body := p.Spinner + " " + theme.AccentStyle.Render(p.Label+"...")
		write(components.TruncateANSI(body, inner), sftpLoadingDrawerRows, false)
	}
}

func (m Frame) renderSFTPPreview(width, maxLines int) string {
	var b strings.Builder
	lines := strings.Split(components.SafeMultiline(m.Drawer.Text), "\n")
	start := min(m.Drawer.Offset, max(0, len(lines)-maxLines))
	end := min(start+maxLines, len(lines))
	title := theme.AccentStyle.Bold(true).Render("Preview")
	position := fmt.Sprintf("%d-%d/%d", start+1, end, len(lines))
	if width >= len(position)+9 {
		title = components.SplitLine(title, theme.MutedStyle.Render(position), width)
	}
	b.WriteString(title)
	for _, line := range lines[start:end] {
		b.WriteByte('\n')
		b.WriteString(theme.ShortcutStyle.Render(components.Truncate(line, width)))
	}

	return b.String()
}

func (m Frame) renderSFTPProgress(width int) string {
	p := m.Progress
	if p == nil {
		return ""
	}
	var pct float64
	snapshot := p.Snapshot()
	if snapshot.Total > 0 {
		pct = float64(snapshot.Done) / float64(snapshot.Total)
		if pct > 1 {
			pct = 1
		}
	}

	speedStr := ""
	if snapshot.Speed > 0 {
		speedStr = components.FormatTransferSpeed(snapshot.Speed)
	}

	barWidth := width
	if barWidth < 20 {
		barWidth = 20
	}

	pctText := fmt.Sprintf("%.0f%%", pct*100)
	rightBudget := max(4, barWidth/3)
	right := pctText
	if speedStr != "" {
		speedBudget := rightBudget - lipgloss.Width(pctText) - 2
		if speedBudget > 0 {
			right += "  " + components.Truncate(speedStr, speedBudget)
		}
	}
	right = components.Truncate(right, rightBudget)

	gapWidth := 2
	leftWidth := barWidth - lipgloss.Width(right) - gapWidth
	if leftWidth < 8 {
		gapWidth = 1
		leftWidth = barWidth - lipgloss.Width(right) - gapWidth
	}
	if leftWidth < 1 {
		right = components.Truncate(right, max(1, barWidth-2))
		leftWidth = barWidth - lipgloss.Width(right) - 1
	}
	if leftWidth < 1 {
		leftWidth = 1
	}

	direction := m.Direction
	fileWidth := leftWidth - lipgloss.Width(direction) - 1
	if fileWidth < 1 {
		fileWidth = 1
	}
	left := strings.TrimSpace(fmt.Sprintf("%s %s", direction, components.TruncateMiddle(snapshot.File, fileWidth)))
	infoLine := theme.WarningStyle.Render(components.FitLine(left, leftWidth)) +
		theme.MutedStyle.Render(strings.Repeat(" ", gapWidth)) +
		theme.AccentStyle.Render(right)
	infoLine = components.FitLine(infoLine, barWidth)

	return infoLine + "\n" + renderProgressBar(pct, barWidth)
}

func renderProgressBar(pct float64, width int) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}
	if width < 1 {
		return ""
	}
	filled := int(float64(width) * pct)
	if pct > 0 && filled == 0 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	bar := theme.SuccessStyle.Render(strings.Repeat("━", filled)) + theme.MutedStyle.Render(strings.Repeat("━", width-filled))
	return bar
}

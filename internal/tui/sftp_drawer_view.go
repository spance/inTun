package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func (p filePage) renderDrawers(b *strings.Builder, width int, layout fileLayout) {
	inner := width - 4
	write := func(body string, height int, focused bool) {
		b.WriteString(panelStyle(width, height, focused).Render(body))
		b.WriteByte('\n')
	}
	switch p.drawer.kind {
	case renameDrawer:
		const label = "Rename: "
		value := truncateMiddle(p.drawer.text, inner-len(label)-1)
		write(warningStyle.Render(label+value+"_"), sftpRenameDrawerRows, true)
	case previewDrawer:
		write(p.renderSFTPPreview(inner, layout.previewRows), layout.previewRows+sftpPreviewFrameRows, true)
	}
	if p.transfer.active {
		write(p.renderSFTPProgress(inner), sftpTransferDrawerRows, false)
	}
	if layout.loading {
		body := p.spinner.View() + " " + accentStyle.Render(p.loadingLabel+"...")
		write(truncateANSI(body, inner), sftpLoadingDrawerRows, false)
	}
}

func (m filePage) renderSFTPPreview(width, maxLines int) string {
	var b strings.Builder
	lines := strings.Split(safeMultiline(m.drawer.text), "\n")
	start := min(m.drawer.offset, max(0, len(lines)-maxLines))
	end := min(start+maxLines, len(lines))
	title := accentStyle.Bold(true).Render("Preview")
	position := fmt.Sprintf("%d-%d/%d", start+1, end, len(lines))
	if width >= len(position)+9 {
		title = splitLine(title, mutedStyle.Render(position), width)
	}
	b.WriteString(title)
	for _, line := range lines[start:end] {
		b.WriteByte('\n')
		b.WriteString(shortcutStyle.Render(truncate(line, width)))
	}

	return b.String()
}

func (m filePage) renderSFTPProgress(width int) string {
	p := m.transfer.progress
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
		speedStr = formatTransferSpeed(snapshot.Speed)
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
			right += "  " + truncate(speedStr, speedBudget)
		}
	}
	right = truncate(right, rightBudget)

	gapWidth := 2
	leftWidth := barWidth - lipgloss.Width(right) - gapWidth
	if leftWidth < 8 {
		gapWidth = 1
		leftWidth = barWidth - lipgloss.Width(right) - gapWidth
	}
	if leftWidth < 1 {
		right = truncate(right, max(1, barWidth-2))
		leftWidth = barWidth - lipgloss.Width(right) - 1
	}
	if leftWidth < 1 {
		leftWidth = 1
	}

	direction := m.transfer.direction
	fileWidth := leftWidth - lipgloss.Width(direction) - 1
	if fileWidth < 1 {
		fileWidth = 1
	}
	left := strings.TrimSpace(fmt.Sprintf("%s %s", direction, truncateMiddle(snapshot.File, fileWidth)))
	infoLine := warningStyle.Render(fitLine(left, leftWidth)) +
		mutedStyle.Render(strings.Repeat(" ", gapWidth)) +
		accentStyle.Render(right)
	infoLine = fitLine(infoLine, barWidth)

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
	bar := successStyle.Render(strings.Repeat("━", filled)) + mutedStyle.Render(strings.Repeat("━", width-filled))
	return bar
}

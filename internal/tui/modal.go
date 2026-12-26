package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type ModalView struct {
	content        string
	width          int
	title, actions string
	rows           []string
}

type ModalSeverity int

const (
	ModalInfo ModalSeverity = iota
	ModalWarning
	ModalDanger
)

type ModalField struct {
	Label string
	Value string
}

type ModalAction struct {
	Key   string
	Label string
}

type ModalSpec struct {
	Title    string
	Severity ModalSeverity
	Body     []string
	Fields   []ModalField
	Actions  []ModalAction
	Width    int
}

func overlayCentered(base string, modal ModalView, width, height int) string {
	if modal.content == "" {
		return base
	}

	width = renderWidth(width)
	height = renderHeight(height)
	lines := make([]string, height)
	for i := range lines {
		lines[i] = strings.Repeat(" ", width)
	}

	modalLines := strings.Split(modal.content, "\n")
	top := (height - len(modalLines)) / 2
	if top < 0 {
		top = 0
	}
	left := (width - modal.width) / 2
	if left < 0 {
		left = 0
	}

	for i, modalLine := range modalLines {
		row := top + i
		if row >= len(lines) {
			break
		}
		lines[row] = modalLineOnMask(modalLine, left, width)
	}

	return strings.Join(lines, "\n")
}

func modalFrame(screenWidth, preferred int) lipgloss.Style {
	if preferred <= 0 {
		preferred = 72
	}
	width, padding := min(preferred, screenWidth-4), 2
	if screenWidth < 44 {
		// Keep even the longer download direction on one line at 32 columns.
		width, padding = screenWidth, 1
	}
	return lipgloss.NewStyle().
		Width(width).
		Border(uiBorder()).
		BorderForegroundBlend(colorWarning, colorAccent2).
		Padding(1, padding)
}

func renderModal(screenWidth int, body string, modalWidth int) ModalView {
	return drawModal(modalFrame(screenWidth, modalWidth), strings.Split(body, "\n"))
}

func drawModal(style lipgloss.Style, lines []string) ModalView {
	contentWidth := max(1, style.GetWidth()-style.GetHorizontalFrameSize())
	for i, line := range lines {
		lines[i] = fitLine(line, contentWidth)
	}
	rendered := style.Render(strings.Join(lines, "\n"))
	return ModalView{
		content: rendered,
		width:   maxLineWidth(rendered),
	}
}

func renderModalSpec(width int, spec ModalSpec) ModalView {
	frame := modalFrame(width, spec.Width)
	inner := max(1, frame.GetWidth()-frame.GetHorizontalFrameSize())
	title := modalTitleStyle(spec.Severity).Render(truncate(spec.Title, inner-2))
	var rows []string
	for i, line := range spec.Body {
		if line == "" {
			continue
		}
		style := shortcutStyle
		if i == 0 {
			style = selectedStyle
		}
		for _, part := range strings.Split(ansi.HardwrapWc(safeInline(line), inner, true), "\n") {
			rows = append(rows, style.Render(part))
		}
	}
	for _, field := range spec.Fields {
		label := accentStyle.Bold(true).Render(safeInline(field.Label) + ": ")
		value := safeInline(field.Value)
		if lipgloss.Width(label)+lipgloss.Width(value) <= inner {
			rows = append(rows, label+value)
		} else {
			rows = append(rows, label)
			rows = append(rows, strings.Split(ansi.HardwrapWc(value, inner, true), "\n")...)
		}
	}
	actions := renderModalActions(spec.Actions)
	if lipgloss.Width(actions) > inner {
		var parts []string
		for _, a := range spec.Actions {
			k, _, _ := strings.Cut(a.Key, "/")
			parts = append(parts, k+" "+a.Label)
		}
		actions = strings.Join(parts, " ")
		if lipgloss.Width(actions) > inner && len(parts) == 2 {
			cancel, _, _ := strings.Cut(parts[1], " ")
			actions = parts[0] + "  " + cancel
		}
	}
	actions = shortcutStyle.Render(actions)
	lines := append([]string{title, ""}, rows...)
	if actions != "" {
		lines = append(lines, "", actions)
	}
	view := drawModal(frame, lines)
	view.title, view.rows, view.actions = title, rows, actions
	return view
}

func (v ModalView) visibleRows(height int) int {
	return max(1, height-4) // borders, title and actions
}

// On short terminals only the body scrolls. Approval keys stay visible
// even when the file list, target paths or fingerprint need several rows.
func (v ModalView) fit(height, offset int) ModalView {
	if len(v.rows) == 0 || lipgloss.Height(v.content) <= height {
		return v
	}
	n := v.visibleRows(height)
	start := min(offset, max(0, len(v.rows)-n))
	end := min(start+n, len(v.rows))
	width := v.width - 4
	title := v.title
	if len(v.rows) > n {
		hint := accentStyle.Render(" ↑↓")
		title = splitLine(title, hint, width)
	}
	lines := append([]string{fitLine(title, width)}, v.rows[start:end]...)
	lines = append(lines, fitLine(v.actions, width))
	v.content = lipgloss.NewStyle().Width(v.width).Padding(0, 1).Border(uiBorder()).
		BorderForeground(colorAccent).Render(strings.Join(lines, "\n"))
	return v
}

func modalTitleStyle(severity ModalSeverity) lipgloss.Style {
	bg := colorAccent
	fg := colorPanel
	if severity == ModalWarning {
		bg = colorWarning
	}
	if severity == ModalDanger {
		bg = colorDanger
		fg = colorSelected
	}
	return lipgloss.NewStyle().
		Background(bg).
		Foreground(fg).
		Bold(true).
		Padding(0, 1)
}

func renderModalActions(actions []ModalAction) string {
	parts := make([]string, 0, len(actions))
	for _, action := range actions {
		parts = append(parts, "["+safeInline(action.Key)+"] "+safeInline(action.Label))
	}
	return strings.Join(parts, "    ")
}

func modalMessageParts(msg string) ([]string, []ModalField) {
	var body []string
	var fields []ModalField
	for _, line := range strings.Split(msg, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "SOURCE:"):
			fields = append(fields, ModalField{Label: "SOURCE", Value: strings.TrimSpace(strings.TrimPrefix(trimmed, "SOURCE:"))})
		case strings.HasPrefix(trimmed, "DESTINATION:"):
			fields = append(fields, ModalField{Label: "DESTINATION", Value: strings.TrimSpace(strings.TrimPrefix(trimmed, "DESTINATION:"))})
		case strings.HasPrefix(trimmed, "FROM:"):
			fields = append(fields, ModalField{Label: "FROM", Value: strings.TrimSpace(strings.TrimPrefix(trimmed, "FROM:"))})
		case strings.HasPrefix(trimmed, "TO:"):
			fields = append(fields, ModalField{Label: "TO", Value: strings.TrimSpace(strings.TrimPrefix(trimmed, "TO:"))})
		default:
			body = append(body, trimmed)
		}
	}
	return body, fields
}

func modalLineOnMask(overlay string, left, width int) string {
	if left >= width {
		return strings.Repeat(" ", width)
	}
	overlayWidth := lipgloss.Width(overlay)
	if overlayWidth <= 0 {
		return strings.Repeat(" ", width)
	}
	if left+overlayWidth > width {
		overlay = truncateANSI(overlay, width-left)
		overlayWidth = lipgloss.Width(overlay)
	}
	right := width - left - overlayWidth
	if right < 0 {
		right = 0
	}
	return strings.Repeat(" ", left) + overlay + strings.Repeat(" ", right)
}

func maxLineWidth(content string) int {
	maxWidth := 0
	for _, line := range strings.Split(content, "\n") {
		if w := lipgloss.Width(line); w > maxWidth {
			maxWidth = w
		}
	}
	return maxWidth
}

package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/tui/theme"
)

// ModalView carries measured content and the scrollable part of a dialog.
type ModalView struct {
	Content        string
	Width          int
	title, actions string
	rows           []string
}

// ModalSeverity selects the title treatment without changing keyboard behavior.
type ModalSeverity int

const (
	ModalInfo ModalSeverity = iota
	ModalWarning
	ModalDanger
	ModalSuccess
)

// ModalField keeps labels separate from potentially long, untrusted values.
type ModalField struct {
	Label string
	Value string
}

// ModalAction describes a visible choice; the active layer handles the key.
type ModalAction struct {
	Key   string
	Label string
}

// ModalSpec describes a masked dialog before width and height constraints are
// applied.
type ModalSpec struct {
	Title    string
	Severity ModalSeverity
	Body     []string
	Fields   []ModalField
	Actions  []ModalAction
	Width    int
}

// OverlayCentered masks the page completely while a dialog is visible.
func OverlayCentered(base string, modal ModalView, width, height int) string {
	if modal.Content == "" {
		return base
	}

	width = RenderWidth(width)
	height = RenderHeight(height)
	lines := make([]string, height)
	for i := range lines {
		lines[i] = strings.Repeat(" ", width)
	}

	modalLines := strings.Split(modal.Content, "\n")
	top := (height - len(modalLines)) / 2
	if top < 0 {
		top = 0
	}
	left := (width - modal.Width) / 2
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
	return theme.Panel(width, 0, true).Padding(1, padding)
}

// ModalLayout keeps measurement and drawing on the same frame. Columns and
// Rows exclude its borders and padding.
type ModalLayout struct {
	frame         lipgloss.Style
	Columns, Rows int
}

// MeasureModal grows a pre-styled dialog to fit its longest unbroken line.
func MeasureModal(screenWidth, screenHeight, preferred, lineWidth int) ModalLayout {
	frame := modalFrame(screenWidth, preferred)
	if wanted := lineWidth + frame.GetHorizontalFrameSize(); wanted > preferred {
		frame = modalFrame(screenWidth, wanted)
	}
	if screenHeight < 10 {
		frame = frame.PaddingTop(0).PaddingBottom(0)
	}
	return ModalLayout{
		frame:   frame,
		Columns: max(1, frame.GetWidth()-frame.GetHorizontalFrameSize()),
		Rows:    max(1, screenHeight-frame.GetVerticalFrameSize()),
	}
}

// Render frames the visible lines chosen by the caller.
func (l ModalLayout) Render(lines []string) ModalView {
	return drawModal(l.frame, lines)
}

func drawModal(style lipgloss.Style, lines []string) ModalView {
	contentWidth := max(1, style.GetWidth()-style.GetHorizontalFrameSize())
	for i, line := range lines {
		lines[i] = FitLine(line, contentWidth)
	}
	rendered := style.Render(strings.Join(lines, "\n"))
	return ModalView{
		Content: rendered,
		Width:   maxLineWidth(rendered),
	}
}

// RenderModalSpec wraps untrusted fields independently of the fixed actions.
func RenderModalSpec(width int, spec ModalSpec) ModalView {
	frame := modalFrame(width, spec.Width)
	inner := max(1, frame.GetWidth()-frame.GetHorizontalFrameSize())
	title := ModalTitleStyle(spec.Severity).Render(Truncate(spec.Title, inner-2))
	var rows []string
	for i, line := range spec.Body {
		if line == "" {
			continue
		}
		style := theme.ShortcutStyle
		if i == 0 {
			style = theme.SelectedStyle
		}
		for _, part := range strings.Split(ansi.HardwrapWc(SafeInline(line), inner, true), "\n") {
			rows = append(rows, style.Render(part))
		}
	}
	for _, field := range spec.Fields {
		label := theme.AccentStyle.Bold(true).Render(SafeInline(field.Label) + ": ")
		value := SafeInline(field.Value)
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
		actions = theme.ShortcutStyle.Render(actions)
	}
	lines := append([]string{title, ""}, rows...)
	if actions != "" {
		lines = append(lines, "", actions)
	}
	view := drawModal(frame, lines)
	view.title, view.rows, view.actions = title, rows, actions
	return view
}

// RowCount returns the number of wrapped body lines.
func (v ModalView) RowCount() int { return len(v.rows) }

// VisibleRows reserves space for the border, title and actions in a short dialog.
func (v ModalView) VisibleRows(height int) int {
	return max(1, height-4) // borders, title and actions
}

// On short terminals only the body scrolls. Approval keys stay visible
// even when the file list, target paths or fingerprint need several rows.
func (v ModalView) Fit(height, offset int) ModalView {
	if len(v.rows) == 0 || lipgloss.Height(v.Content) <= height {
		return v
	}
	n := v.VisibleRows(height)
	start := min(max(0, offset), max(0, len(v.rows)-n))
	end := min(start+n, len(v.rows))
	width := v.Width - 4
	title := v.title
	if len(v.rows) > n {
		// The title badge already includes a trailing cell. At 32 columns
		// an extra space would truncate the outcome ("with skips").
		hint := theme.AccentStyle.Render("↑↓")
		title = SplitLine(title, hint, width)
	}
	lines := append([]string{FitLine(title, width)}, v.rows[start:end]...)
	lines = append(lines, FitLine(v.actions, width))
	v.Content = theme.Panel(v.Width, 0, true).Render(strings.Join(lines, "\n"))
	return v
}

// ModalTitleStyle chooses a title badge by severity.
func ModalTitleStyle(severity ModalSeverity) lipgloss.Style {
	bg := theme.ColorAccent
	switch severity {
	case ModalWarning:
		bg = theme.ColorWarning
	case ModalDanger:
		bg = theme.ColorDanger
	case ModalSuccess:
		bg = theme.ColorSuccess
	}
	return theme.Badge(bg)
}

func renderModalActions(actions []ModalAction) string {
	parts := make([]string, 0, len(actions))
	for _, action := range actions {
		parts = append(parts, theme.KeyStyle.Render("["+SafeInline(action.Key)+"]")+" "+theme.ShortcutStyle.Render(SafeInline(action.Label)))
	}
	return strings.Join(parts, "    ")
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
		overlay = TruncateANSI(overlay, width-left)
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

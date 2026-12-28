package components

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Surface fills unpainted cells after composition. Nested ANSI resets cannot
// punch holes through the background, and explicit badges keep their colors.
func Surface(text string, width int, bg color.Color) string {
	layer := lipgloss.NewLayer(text)
	canvas := lipgloss.NewCanvas(width, layer.Height()).Compose(layer)
	for y := range canvas.Height() {
		for x := range canvas.Width() {
			cell := canvas.CellAt(x, y)
			if cell.Width > 0 && cell.Style.Bg == nil {
				cell.Style.Bg = bg
			}
		}
	}
	return canvas.Render()
}

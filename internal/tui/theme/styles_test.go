package theme

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestFocusLeavesPanelGeometryUnchanged(t *testing.T) {
	for _, focused := range []bool{false, true} {
		frame := Panel(32, 6, focused).Render("entry")
		if lipgloss.Width(frame) != 32 || lipgloss.Height(frame) != 6 {
			t.Fatalf("unexpected panel geometry (focused=%v)", focused)
		}
	}
}

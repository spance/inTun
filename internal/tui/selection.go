package tui

// A selection is a zero-based cursor and the first visible item.
type selection struct {
	index, offset int
}

func (s *selection) fit(count, visible int) {
	visible = max(1, visible)
	s.index = max(0, min(s.index, count-1))
	s.offset = clampScroll(s.index, s.offset, visible)
	s.offset = max(0, min(s.offset, count-visible))
}

func (s *selection) navigate(key string, count, visible int) bool {
	switch key {
	case "up", "k":
		s.index--
	case "down", "j":
		s.index++
	case "pgup":
		s.index -= visible
	case "pgdown":
		s.index += visible
	case "home":
		s.index = 0
	case "end":
		s.index = count - 1
	default:
		return false
	}
	s.fit(count, visible)
	return true
}

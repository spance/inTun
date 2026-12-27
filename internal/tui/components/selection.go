package components

// Selection is a zero-based cursor and the first visible item.
type Selection struct {
	Index, Offset int
}

// Fit clamps both cursor and viewport after a resize or a shorter listing.
func (s *Selection) Fit(count, visible int) {
	visible = max(1, visible)
	s.Index = max(0, min(s.Index, count-1))
	s.Offset = clampScroll(s.Index, s.Offset, visible)
	s.Offset = max(0, min(s.Offset, count-visible))
}

// Navigate applies a movement key and reports whether it was recognized.
func (s *Selection) Navigate(key string, count, visible int) bool {
	switch key {
	case "up", "k":
		s.Index--
	case "down", "j":
		s.Index++
	case "pgup":
		s.Index -= visible
	case "pgdown":
		s.Index += visible
	case "home":
		s.Index = 0
	case "end":
		s.Index = count - 1
	default:
		return false
	}
	s.Fit(count, visible)
	return true
}

func clampScroll(cursor, scroll, height int) int {
	if cursor < scroll {
		return cursor
	}
	if cursor >= scroll+height {
		return cursor - height + 1
	}
	if scroll < 0 {
		return 0
	}
	return scroll
}

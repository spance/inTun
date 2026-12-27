package wizard

import "unicode"

const (
	hostListHeight = 30
	typeListHeight = 12
	compactHeight  = 12
)

func selectListHeight(height, maxHeight int) int {
	listHeight := height - 8
	if listHeight > maxHeight {
		listHeight = maxHeight
	}
	if listHeight < 5 {
		listHeight = 5
	}
	return listHeight
}

func hostSelectVisibleItems(height int) int {
	return selectListVisibleItems(height, hostListHeight)
}

func selectListVisibleItems(height, maxItems int) int {
	rowHeight := 3
	items := selectListHeight(height, maxItems*rowHeight) / rowHeight
	if items < 1 {
		return 1
	}
	if items > maxItems {
		return maxItems
	}
	return items
}

func validPortInputRune(r rune, allowAddr bool) bool {
	if r >= '0' && r <= '9' {
		return true
	}
	return allowAddr && unicode.IsPrint(r) && !unicode.IsSpace(r)
}

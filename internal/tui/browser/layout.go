package browser

const (
	sftpFrameRows           = 2 // top bar and shortcuts
	sftpPanelRowsAroundList = 5 // two borders, title, breadcrumb and columns
	sftpRenameDrawerRows    = 3
	sftpTransferDrawerRows  = 4
	sftpLoadingDrawerRows   = 3
	sftpPreviewFrameRows    = 3
)

// Layout shares row budgets between navigation and rendering.
type Layout struct {
	ListRows, PreviewRows    int
	compact, detail, loading bool
}

// Reserve space for active work first. Keep at least a path and the cursor
// visible, even at the minimum supported terminal height.
func (p Frame) Layout() Layout {
	var layout Layout
	rows := p.Height - sftpFrameRows
	switch p.Drawer.Kind {
	case Rename:
		rows -= sftpRenameDrawerRows
	case Preview:
		layout.PreviewRows = max(1, min(p.previewHeight(), rows-sftpPreviewFrameRows-2))
		rows -= sftpPreviewFrameRows + layout.PreviewRows
	}
	if p.Transferring {
		rows -= sftpTransferDrawerRows
	}
	if p.Loading && rows >= sftpLoadingDrawerRows+2 {
		layout.loading = true
		rows -= sftpLoadingDrawerRows
	}
	if rows <= sftpPanelRowsAroundList {
		layout.compact = true
		layout.ListRows = max(1, rows-1)
		return layout
	}
	rows -= sftpPanelRowsAroundList
	if rows > 1 {
		layout.detail = true
		rows--
	}
	layout.ListRows = rows
	return layout
}

func (p Frame) previewHeight() int {
	return max(4, min(8, p.Height/4))
}

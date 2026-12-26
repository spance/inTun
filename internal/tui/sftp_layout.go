package tui

const (
	sftpFrameRows           = 2 // top bar and shortcuts
	sftpPanelRowsAroundList = 5 // two borders, title, breadcrumb and columns
	sftpRenameDrawerRows    = 3
	sftpTransferDrawerRows  = 4
	sftpLoadingDrawerRows   = 3
	sftpPreviewFrameRows    = 3
)

type fileLayout struct {
	listRows, previewRows    int
	compact, detail, loading bool
}

// Reserve space for active work first. Keep at least a path and the cursor
// visible, even at the minimum supported terminal height.
func (p filePage) layout() fileLayout {
	var layout fileLayout
	rows := p.height - sftpFrameRows
	switch p.drawer.kind {
	case renameDrawer:
		rows -= sftpRenameDrawerRows
	case previewDrawer:
		layout.previewRows = max(1, min(p.previewHeight(), rows-sftpPreviewFrameRows-2))
		rows -= sftpPreviewFrameRows + layout.previewRows
	}
	if p.transfer.active {
		rows -= sftpTransferDrawerRows
	}
	if p.operation.active && rows >= sftpLoadingDrawerRows+2 {
		layout.loading = true
		rows -= sftpLoadingDrawerRows
	}
	if rows <= sftpPanelRowsAroundList {
		layout.compact = true
		layout.listRows = max(1, rows-1)
		return layout
	}
	rows -= sftpPanelRowsAroundList
	if rows > 1 {
		layout.detail = true
		rows--
	}
	layout.listRows = rows
	return layout
}

func (p filePage) previewHeight() int {
	return max(4, min(8, p.height/4))
}

package tui

import (
	"path/filepath"

	"github.com/spance/intun/internal/sftp"
)

type fileSide int

const (
	local fileSide = iota
	remote
)

func (s fileSide) label() string {
	if s == local {
		return "LOCAL"
	}
	return "REMOTE"
}

func (s fileSide) child(dir, name string) string {
	if s == local {
		return filepath.Join(dir, name)
	}
	return sftp.JoinRemotePath(dir, name)
}

func (s fileSide) parent(dir string) string {
	if s == local {
		return filepath.Dir(dir)
	}
	return sftp.RemoteDir(dir)
}

type filePanel struct {
	dir    string
	files  []sftp.FileEntry
	cursor selection // index zero is the parent directory
}

func (p filePanel) selected() (sftp.FileEntry, bool) {
	i := p.cursor.index - 1
	if i < 0 || i >= len(p.files) {
		return sftp.FileEntry{}, false
	}
	return p.files[i], true
}

func (p filePage) activePanel() *filePanel { return &p.panels[p.focus] }

func (p filePage) selectedEntry() (sftp.FileEntry, bool) {
	entry, ok := p.activePanel().selected()
	if !ok {
		p.setStatusMsg("No file selected")
		return sftp.FileEntry{}, false
	}
	if !sftp.ValidEntryName(entry.Name) {
		p.setStatusMsg("Invalid file name")
		return sftp.FileEntry{}, false
	}
	return entry, true
}

func (p filePage) fitPanels() {
	visible := p.layout().listRows
	for i := range p.panels {
		panel := &p.panels[i]
		panel.cursor.fit(len(panel.files)+1, visible)
	}
}

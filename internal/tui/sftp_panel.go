package tui

import (
	"path/filepath"
	"strings"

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

func (s fileSide) base(path string) string {
	if s == local {
		return filepath.Base(path)
	}
	return sftp.RemoteBase(path)
}

type filePanel struct {
	dir    string
	files  []sftp.FileEntry
	cursor selection // index zero is the parent directory
}

func (p *filePanel) selectName(name string) {
	if name == "" {
		return
	}
	for i, entry := range p.files {
		if entry.Name == name {
			p.cursor.index = i + 1
			return
		}
	}
}

func (p *filePanel) replaceListing(files []sftp.FileEntry, name string) {
	if name == "" {
		entry, _ := p.selected()
		name = entry.Name
	}
	p.files = files
	p.selectName(name)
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
	layout := p.layout()
	visible := layout.listRows
	if p.drawer.kind == previewDrawer {
		total := strings.Count(p.drawer.text, "\n") + 1
		p.drawer.offset = min(p.drawer.offset, max(0, total-layout.previewRows))
	}
	for i := range p.panels {
		panel := &p.panels[i]
		panel.cursor.fit(len(panel.files)+1, visible)
	}
}

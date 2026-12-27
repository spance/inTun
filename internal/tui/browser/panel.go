package browser

import (
	"path/filepath"
	"strings"

	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/components"
)

// Side selects local filesystem or remote POSIX path semantics.
type Side int

const (
	Local Side = iota
	Remote
)

func (s Side) label() string {
	if s == Local {
		return "LOCAL"
	}
	return "REMOTE"
}

// Child joins one validated entry name to its directory.
func (s Side) Child(dir, name string) string {
	if s == Local {
		return filepath.Join(dir, name)
	}
	return sftp.JoinRemotePath(dir, name)
}

// Parent keeps the filesystem root stable when navigating up.
func (s Side) Parent(dir string) string {
	if s == Local {
		return filepath.Dir(dir)
	}
	return sftp.RemoteDir(dir)
}

// Base extracts the entry to reselect after moving to its parent.
func (s Side) Base(path string) string {
	if s == Local {
		return filepath.Base(path)
	}
	return sftp.RemoteBase(path)
}

// Panel holds a listing and its cursor. Row zero is the synthetic parent.
type Panel struct {
	Dir     string
	Entries []sftp.FileEntry
	Cursor  components.Selection // index zero is the parent directory
}

// SelectName leaves the cursor in place if the name disappeared.
func (p *Panel) SelectName(name string) {
	if name == "" {
		return
	}
	for i, entry := range p.Entries {
		if entry.Name == name {
			p.Cursor.Index = i + 1
			return
		}
	}
}

// ReplaceListing restores a named entry, defaulting to the previous selection.
func (p *Panel) ReplaceListing(files []sftp.FileEntry, name string) {
	if name == "" {
		entry, _ := p.Selected()
		name = entry.Name
	}
	p.Entries = files
	p.SelectName(name)
}

// Selected excludes the synthetic parent and stale cursor positions.
func (p Panel) Selected() (sftp.FileEntry, bool) {
	i := p.Cursor.Index - 1
	if i < 0 || i >= len(p.Entries) {
		return sftp.FileEntry{}, false
	}
	return p.Entries[i], true
}

// ActivePanel returns the focused panel for the current update.
func (p *Model) ActivePanel() *Panel { return &p.Panels[p.Focus] }

// Fit keeps both cursors and the preview within the current layout.
func (p Frame) Fit() {
	layout := p.Layout()
	visible := layout.ListRows
	if p.Drawer.Kind == Preview {
		total := strings.Count(p.Drawer.Text, "\n") + 1
		p.Drawer.Offset = min(p.Drawer.Offset, max(0, total-layout.PreviewRows))
	}
	for i := range p.Panels {
		panel := &p.Panels[i]
		panel.Cursor.Fit(len(panel.Entries)+1, visible)
	}
}

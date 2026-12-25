package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
)

func (p filePage) previewFile() tea.Cmd {
	entry, ok := p.selectedEntry()
	if !ok {
		return nil
	}
	if entry.IsDir {
		p.setStatusMsg("Cannot preview a directory")
		return nil
	}
	return p.preview(p.focus, p.focus.child(p.activePanel().dir, entry.Name))
}

func (p filePage) confirmRename() tea.Cmd {
	name := p.drawer.text
	p.drawer = fileDrawer{}
	entry, ok := p.selectedEntry()
	if !ok || name == "" || name == entry.Name {
		return nil
	}
	if err := validateRenameName(name); err != nil {
		p.setStatusMsg(fmt.Sprintf("Rename failed: %v", err))
		return nil
	}
	dir := p.activePanel().dir
	return p.rename(p.focus, p.focus.child(dir, entry.Name), p.focus.child(dir, name))
}

func validateRenameName(name string) error {
	if strings.TrimSpace(name) != name || name == "" {
		return fmt.Errorf("name must not be empty or padded")
	}
	if name == "." || name == ".." {
		return fmt.Errorf("name must be a file name")
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("name must not contain path separators")
	}
	if !sftp.ValidEntryName(name) {
		return fmt.Errorf("invalid file name")
	}
	return nil
}

package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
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
	return p.preview(p.Focus, p.Focus.Child(p.ActivePanel().Dir, entry.Name))
}

func (p filePage) confirmRename() tea.Cmd {
	name := p.Drawer.Text
	p.Drawer = browser.Drawer{}
	entry, ok := p.selectedEntry()
	if !ok || name == "" || name == entry.Name {
		return nil
	}
	if err := validateRenameName(name); err != nil {
		p.setStatusMsg(fmt.Sprintf("Rename failed: %v", err))
		return nil
	}
	dir := p.ActivePanel().Dir
	return p.rename(p.Focus, p.Focus.Child(dir, entry.Name), p.Focus.Child(dir, name))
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

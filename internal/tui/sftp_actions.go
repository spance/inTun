package tui

import (
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (p filePage) key(msg tea.KeyMsg) (exit bool, cmd tea.Cmd) {
	defer p.fitPanels()
	if plan := p.pending; plan != nil {
		switch {
		case key.Matches(msg, fileKeys.Confirm):
			p.pending = nil
			return false, p.executeSync(plan.Confirmed())
		case key.Matches(msg, fileKeys.Cancel):
			p.pending = nil
		}
		return false, nil
	}
	switch p.drawer.kind {
	case renameDrawer:
		return false, p.renameKey(msg)
	case previewDrawer:
		if key.Matches(msg, fileKeys.ClosePreview) {
			p.drawer = fileDrawer{}
		} else if key.Matches(msg, fileKeys.Navigate) {
			total := strings.Count(p.drawer.text, "\n") + 1
			p.drawer.offset = scrollOffset(msg.String(), p.drawer.offset, total, p.layout().previewRows)
		}
		return false, nil
	}
	if key.Matches(msg, fileKeys.Close) {
		p.statusMsg, p.statusTicks = "", 0
		return true, closeFileClient(p.detach())
	}
	if p.operation.active {
		p.setStatusMsg(p.loadingLabel + "...")
		return false, nil
	}
	return false, p.browseKey(msg)
}

func (p filePage) browseKey(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, fileKeys.Switch):
		if p.focus == local {
			p.focus = remote
		} else {
			p.focus = local
		}
	case key.Matches(msg, fileKeys.Navigate):
		panel := p.activePanel()
		panel.cursor.navigate(msg.String(), len(panel.files)+1, p.layout().listRows)
	case key.Matches(msg, fileKeys.Open):
		return p.enterDir()
	case key.Matches(msg, fileKeys.Parent):
		return p.navigate(p.focus, p.focus.parent(p.activePanel().dir))
	case key.Matches(msg, fileKeys.Sync, fileKeys.SyncDir, fileKeys.Preview, fileKeys.Rename, fileKeys.Refresh):
		if p.transfer.active {
			p.setStatusMsg("Wait for transfer to complete")
			return nil
		}
		if key.Matches(msg, fileKeys.Refresh) {
			return p.refresh()
		}
		if key.Matches(msg, fileKeys.Preview) {
			return p.previewFile()
		}
		if key.Matches(msg, fileKeys.Rename) {
			if entry, ok := p.selectedEntry(); ok {
				p.drawer = fileDrawer{kind: renameDrawer, text: entry.Name}
			}
			return nil
		}
		return p.startSync(key.Matches(msg, fileKeys.SyncDir))
	}
	return nil
}

func (p filePage) renameKey(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, fileKeys.Confirm):
		return p.confirmRename()
	case key.Matches(msg, fileKeys.Cancel):
		p.drawer = fileDrawer{}
	case msg.String() == "ctrl+u":
		p.drawer.text = ""
	case msg.String() == "backspace":
		_, size := utf8.DecodeLastRuneInString(p.drawer.text)
		p.drawer.text = p.drawer.text[:len(p.drawer.text)-size]
	default:
		p.drawer.text += msg.Key().Text
	}
	return nil
}

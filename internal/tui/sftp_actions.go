package tui

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func (p filePage) key(msg tea.KeyMsg) (exit bool, cmd tea.Cmd) {
	keys := defaultSFTPKeyMap
	defer p.fitPanels()
	if plan := p.pending; plan != nil {
		switch {
		case matchKey(msg, keys.Confirm):
			p.pending = nil
			return false, p.executeSync(plan.Confirmed())
		case matchKey(msg, keys.Cancel):
			p.pending = nil
		}
		return false, nil
	}
	switch p.drawer.kind {
	case renameDrawer:
		return false, p.renameKey(msg)
	case previewDrawer:
		if matchKey(msg, keys.Close) {
			p.drawer = fileDrawer{}
		}
		return false, nil
	}
	if matchKey(msg, keys.Close) {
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
	keys := defaultSFTPKeyMap
	switch {
	case matchKey(msg, keys.Switch):
		if p.focus == local {
			p.focus = remote
		} else {
			p.focus = local
		}
	case matchKey(msg, keys.Up), matchKey(msg, keys.Down), matchKey(msg, keys.PageUp), matchKey(msg, keys.PageDown):
		panel := p.activePanel()
		panel.cursor.navigate(msg.String(), len(panel.files)+1, p.layout().listRows)
	case matchKey(msg, keys.Open):
		return p.enterDir()
	case matchKey(msg, keys.Sync), matchKey(msg, keys.SyncDir), matchKey(msg, keys.Preview), matchKey(msg, keys.Rename):
		if p.transfer.active {
			p.setStatusMsg("Wait for transfer to complete")
			return nil
		}
		if matchKey(msg, keys.Preview) {
			return p.previewFile()
		}
		if matchKey(msg, keys.Rename) {
			if entry, ok := p.selectedEntry(); ok {
				p.drawer = fileDrawer{kind: renameDrawer, text: entry.Name}
			}
			return nil
		}
		return p.startSync(matchKey(msg, keys.SyncDir))
	}
	return nil
}

func (p filePage) renameKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		return p.confirmRename()
	case "esc":
		p.drawer = fileDrawer{}
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(p.drawer.text)
		p.drawer.text = p.drawer.text[:len(p.drawer.text)-size]
	default:
		p.drawer.text += msg.Key().Text
	}
	return nil
}

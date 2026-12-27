package tui

import (
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/tui/browser"
)

func (p filePage) key(msg tea.KeyMsg) (exit bool, cmd tea.Cmd) {
	defer p.frame().Fit()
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
	switch p.Drawer.Kind {
	case browser.Rename:
		return false, p.renameKey(msg)
	case browser.Preview:
		if key.Matches(msg, fileKeys.ClosePreview) {
			p.Drawer = browser.Drawer{}
		} else if key.Matches(msg, fileKeys.Navigate) {
			total := strings.Count(p.Drawer.Text, "\n") + 1
			p.Drawer.Offset = scrollOffset(msg.String(), p.Drawer.Offset, total, p.frame().Layout().PreviewRows)
		}
		return false, nil
	}
	if key.Matches(msg, fileKeys.Close) {
		p.notice.Message, p.statusTicks = "", 0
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
		if p.Focus == browser.Local {
			p.Focus = browser.Remote
		} else {
			p.Focus = browser.Local
		}
	case key.Matches(msg, fileKeys.Navigate):
		panel := p.ActivePanel()
		panel.Cursor.Navigate(msg.String(), len(panel.Entries)+1, p.frame().Layout().ListRows)
	case key.Matches(msg, fileKeys.Open):
		return p.enterDir()
	case key.Matches(msg, fileKeys.Parent):
		return p.navigate(p.Focus, p.Focus.Parent(p.ActivePanel().Dir))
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
				p.Drawer = browser.Drawer{Kind: browser.Rename, Text: entry.Name}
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
		p.Drawer = browser.Drawer{}
	case msg.String() == "ctrl+u":
		p.Drawer.Text = ""
	case msg.String() == "backspace":
		_, size := utf8.DecodeLastRuneInString(p.Drawer.Text)
		p.Drawer.Text = p.Drawer.Text[:len(p.Drawer.Text)-size]
	default:
		p.Drawer.Text += msg.Key().Text
	}
	return nil
}

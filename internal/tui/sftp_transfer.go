package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
)

func (p filePage) startSync(recursive bool) tea.Cmd {
	entry, ok := p.selectedEntry()
	if !ok {
		return nil
	}
	switch {
	case entry.IsDir && !recursive:
		p.setStatusMsg("Use [r] for directory sync")
		return nil
	case !entry.IsDir && recursive:
		p.setStatusMsg("Use [s] for file sync")
		return nil
	}
	request := sftp.SyncRequest{
		Direction: sftp.SyncUpload,
		Source:    browser.Local.Child(p.Panels[browser.Local].Dir, entry.Name),
		Target:    browser.Remote.Child(p.Panels[browser.Remote].Dir, entry.Name),
		Recursive: recursive,
	}
	if p.Focus == browser.Remote {
		request.Direction = sftp.SyncDownload
		request.Source, request.Target = request.Target, request.Source
	}
	return p.planSync(request)
}

func transferArrow(request sftp.SyncRequest) string {
	if request.Direction == sftp.SyncDownload {
		if request.Recursive {
			return "⇣"
		}
		return "↓"
	}
	if request.Recursive {
		return "⇡"
	}
	return "↑"
}

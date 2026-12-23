package tui

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
)

func (m Model) startSync(recursive bool) (Model, tea.Cmd) {
	files := m.currentSFTPFiles()
	cursor := m.sftpCursor[m.sftpFocus]
	if cursor <= 0 || cursor > len(files) {
		m.setStatusMsg("No file selected")
		return m, nil
	}
	entry := files[cursor-1]
	switch {
	case !sftp.ValidEntryName(entry.Name):
		m.setStatusMsg("Invalid file name")
		return m, nil
	case entry.IsDir && !recursive:
		m.setStatusMsg("Use [r] for directory sync")
		return m, nil
	case !entry.IsDir && recursive:
		m.setStatusMsg("Use [s] for file sync")
		return m, nil
	}
	request := sftp.SyncRequest{
		Direction: sftp.SyncUpload,
		Source:    filepath.Join(m.sftpLocalDir, entry.Name),
		Target:    sftp.JoinRemotePath(m.sftpRemoteDir, entry.Name),
		Recursive: recursive,
	}
	if m.sftpFocus == 1 {
		request.Direction = sftp.SyncDownload
		request.Source, request.Target = request.Target, request.Source
	}
	return m.planSync(request)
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

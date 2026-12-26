package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
)

type sftpPreviewResultMsg struct {
	operationID int
	content     string
	err         error
}

type sftpRenameResultMsg struct {
	operationID int
	focus       fileSide
	name        string
	err         error
}

type sftpRefreshResultMsg struct {
	operationID int
	selectNames [2]string
	localFiles  []sftp.FileEntry
	remoteFiles []sftp.FileEntry
	localErr    error
	remoteErr   error
}

func (m filePage) preview(focus fileSide, path string) tea.Cmd {
	operationID, ctx := m.begin("Loading preview")
	client := m.client
	return func() tea.Msg {
		result := sftpPreviewResultMsg{operationID: operationID}
		if focus == local {
			result.content, result.err = sftp.PreviewLocal(ctx, path)
		} else if client == nil {
			result.err = fmt.Errorf("SFTP client is not connected")
		} else {
			result.content, result.err = client.Preview(ctx, path)
		}
		return result
	}
}

func (m filePage) previewed(msg sftpPreviewResultMsg) {
	if !m.operation.finish(msg.operationID) {
		return
	}
	if msg.err != nil {
		m.drawer.text = fmt.Sprintf("Error: %v", msg.err)
	} else {
		m.drawer.text = msg.content
	}
	m.drawer.kind, m.drawer.offset = previewDrawer, 0
}

func (m filePage) rename(focus fileSide, oldPath, newPath string) tea.Cmd {
	operationID, ctx := m.begin("Renaming")
	client := m.client
	return func() tea.Msg {
		result := sftpRenameResultMsg{operationID: operationID, focus: focus, name: focus.base(newPath)}
		if err := ctx.Err(); err != nil {
			result.err = err
			return result
		}
		if focus == local {
			result.err = sftp.RenameLocalNoReplace(oldPath, newPath)
		} else if client == nil {
			result.err = fmt.Errorf("SFTP client is not connected")
		} else {
			result.err = client.Rename(ctx, oldPath, newPath)
		}
		return result
	}
}

func (m filePage) renamed(msg sftpRenameResultMsg) tea.Cmd {
	if !m.operation.finish(msg.operationID) {
		return nil
	}
	if msg.err != nil {
		m.setStatusMsg(fmt.Sprintf("Rename failed: %v", msg.err))
		return nil
	}
	return m.refreshSelecting(msg.focus, msg.name)
}

func (m filePage) refresh() tea.Cmd {
	return m.refreshSelecting(m.focus, "")
}

// The next listing owns the renamed entry. Keep the old slice immutable
// while the read is pending, without copying a potentially large directory.
func (m filePage) refreshSelecting(side fileSide, name string) tea.Cmd {
	operationID, ctx := m.begin("Refreshing")
	client := m.client
	localDir := m.panels[local].dir
	remoteDir := m.panels[remote].dir
	return func() tea.Msg {
		result := sftpRefreshResultMsg{operationID: operationID}
		result.selectNames[side] = name
		result.localFiles, result.localErr = sftp.ReadLocalDir(localDir)
		if client == nil {
			result.remoteErr = fmt.Errorf("SFTP client is not connected")
		} else {
			result.remoteFiles, result.remoteErr = client.ReadRemoteDir(ctx, remoteDir)
		}
		return result
	}
}

func (m filePage) refreshed(msg sftpRefreshResultMsg) {
	if !m.operation.finish(msg.operationID) {
		return
	}
	if msg.localErr == nil {
		m.panels[local].replaceListing(msg.localFiles, msg.selectNames[local])
	}
	if msg.remoteErr == nil {
		m.panels[remote].replaceListing(msg.remoteFiles, msg.selectNames[remote])
	}
	if msg.localErr != nil || msg.remoteErr != nil {
		detail := "Refresh failed"
		if msg.localErr != nil {
			detail += "\nLocal: " + safeInline(msg.localErr.Error())
		}
		if msg.remoteErr != nil {
			detail += "\nRemote: " + safeInline(msg.remoteErr.Error())
		}
		if m.statusConfirm {
			detail = m.statusMsg + "\n" + detail
		}
		m.setStatusConfirm(detail)
	}
}

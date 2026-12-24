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
	err         error
}

type sftpRefreshResultMsg struct {
	operationID int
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
			if err := ctx.Err(); err != nil {
				result.err = err
				return result
			}
			data, err := readPreviewBytes(path, 4096)
			if err != nil {
				result.err = err
				return result
			}
			result.content = string(data)
			if isBinaryContent(result.content) {
				result.content = "[binary file]"
			}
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
	m.drawer.kind = previewDrawer
}

func (m filePage) rename(focus fileSide, oldPath, newPath string) tea.Cmd {
	operationID, ctx := m.begin("Renaming")
	client := m.client
	return func() tea.Msg {
		result := sftpRenameResultMsg{operationID: operationID}
		if err := ctx.Err(); err != nil {
			result.err = err
			return result
		}
		if focus == local {
			result.err = renameLocalNoReplace(oldPath, newPath)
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
	return m.refresh()
}

func (m filePage) refresh() tea.Cmd {
	operationID, ctx := m.begin("Refreshing")
	client := m.client
	localDir := m.panels[local].dir
	remoteDir := m.panels[remote].dir
	return func() tea.Msg {
		result := sftpRefreshResultMsg{operationID: operationID}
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
		m.panels[local].files = msg.localFiles
	}
	if msg.remoteErr == nil {
		m.panels[remote].files = msg.remoteFiles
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

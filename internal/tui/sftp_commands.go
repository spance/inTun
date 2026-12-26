package tui

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
)

type sftpNavigateResultMsg struct {
	operationID int
	focus       fileSide
	path        string
	files       []sftp.FileEntry
	err         error
}

func (p filePage) enterDir() tea.Cmd {
	panel := p.activePanel()
	if panel.cursor.index == 0 {
		return p.navigate(p.focus, p.focus.parent(panel.dir))
	}
	entry, ok := p.selectedEntry()
	if !ok {
		return nil
	}
	if !entry.IsDir {
		p.setStatusMsg("Use [v] to preview, [s] to sync")
		return nil
	}
	return p.navigate(p.focus, p.focus.child(panel.dir, entry.Name))
}

func (m filePage) navigate(focus fileSide, path string) tea.Cmd {
	operationID, ctx := m.begin("Opening directory")
	client := m.client
	return func() tea.Msg {
		result := sftpNavigateResultMsg{operationID: operationID, focus: focus, path: path}
		if err := ctx.Err(); err != nil {
			result.err = err
			return result
		}
		if focus == local {
			result.files, result.err = sftp.ReadLocalDir(path)
		} else if client == nil {
			result.err = fmt.Errorf("SFTP client is not connected")
		} else {
			result.files, result.err = client.ReadRemoteDir(ctx, path)
		}
		return result
	}
}

func (m filePage) navigated(msg sftpNavigateResultMsg) {
	if !m.operation.finish(msg.operationID) {
		return
	}
	if msg.err != nil {
		detail := "Cannot open directory: " + safeInline(msg.err.Error())
		if errors.Is(msg.err, context.Canceled) {
			detail = "Operation cancelled"
		}
		if m.statusConfirm {
			m.setStatusConfirm(m.statusMsg + "\n" + detail)
		} else {
			m.setStatusMsg(detail)
		}
		return
	}
	previous := m.panels[msg.focus].dir
	panel := filePanel{dir: msg.path, files: msg.files}
	if msg.path == msg.focus.parent(previous) && msg.path != previous {
		panel.selectName(msg.focus.base(previous))
	}
	m.panels[msg.focus] = panel
}

package tui

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
)

type sftpNavigateResultMsg struct {
	operationID int
	focus       browser.Side
	path        string
	files       []sftp.FileEntry
	err         error
}

func (p filePage) enterDir() tea.Cmd {
	panel := p.ActivePanel()
	if panel.Cursor.Index == 0 {
		return p.navigate(p.Focus, p.Focus.Parent(panel.Dir))
	}
	entry, ok := p.selectedEntry()
	if !ok {
		return nil
	}
	if !entry.IsDir {
		p.setStatusMsg("Use [v] to preview, [s] to sync")
		return nil
	}
	return p.navigate(p.Focus, p.Focus.Child(panel.Dir, entry.Name))
}

func (m filePage) navigate(focus browser.Side, path string) tea.Cmd {
	operationID, ctx := m.begin("Opening directory")
	client := m.client
	return func() tea.Msg {
		result := sftpNavigateResultMsg{operationID: operationID, focus: focus, path: path}
		if err := ctx.Err(); err != nil {
			result.err = err
			return result
		}
		if focus == browser.Local {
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
		detail := "Cannot open directory: " + components.SafeInline(msg.err.Error())
		if errors.Is(msg.err, context.Canceled) {
			detail = "Operation cancelled"
		}
		if m.notice.RequireAck {
			m.appendStatusError(detail)
		} else {
			m.setStatusMsg(detail)
		}
		return
	}
	previous := m.Panels[msg.focus].Dir
	panel := browser.Panel{Dir: msg.path, Entries: msg.files}
	if msg.path == msg.focus.Parent(previous) && msg.path != previous {
		panel.SelectName(msg.focus.Base(previous))
	}
	m.Panels[msg.focus] = panel
}

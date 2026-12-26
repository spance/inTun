package tui

import (
	"context"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
)

type fileBrowser struct {
	client       *sftp.Client
	tunnelID     int
	hostLabel    string
	panels       [2]filePanel
	focus        fileSide
	drawer       fileDrawer
	pending      *sftp.SyncPlan
	operation    fileJob
	loadingLabel string
	transfer     fileTransfer
	needsRefresh bool
	spinner      spinner.Model
	spinning     bool
}

type fileTransfer struct {
	fileJob
	progress  *sftp.ProgressInfo
	direction string
	previous  int64
}

type drawerKind int

const (
	_ drawerKind = iota
	renameDrawer
	previewDrawer
)

type fileDrawer struct {
	kind   drawerKind
	text   string
	offset int
}

func newFileBrowser() fileBrowser {
	return fileBrowser{spinner: spinner.New(
		spinner.WithSpinner(spinner.MiniDot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(colorAccent)),
	)}
}

// Bound to the current Tea update or view only. Commands capture their inputs,
// never a reference to the page or the application's mutable state.
type filePage struct {
	*fileBrowser
	*noticeState
	ctx           context.Context
	width, height int
}

func (m *Model) filePage() filePage {
	ctx := m.cancelCtx
	if ctx == nil {
		ctx = context.Background()
	}
	return filePage{fileBrowser: &m.files, noticeState: &m.noticeState, ctx: ctx, width: renderWidth(m.width), height: renderHeight(m.height)}
}

func (p filePage) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case sftpNavigateResultMsg:
		p.navigated(msg)
	case sftpPreviewResultMsg:
		p.previewed(msg)
	case sftpRenameResultMsg:
		cmd = p.renamed(msg)
	case sftpRefreshResultMsg:
		p.refreshed(msg)
	case sftpPlanResultMsg:
		cmd = p.planned(msg)
	case sftpTransferResult:
		cmd = p.transferred(msg)
	default:
		return nil
	}
	if cmd == nil && p.needsRefresh && !p.operation.active {
		p.needsRefresh = false
		cmd = p.refresh()
	}
	p.fitPanels()
	return cmd
}

func (p filePage) tick(visible bool) tea.Cmd {
	t := &p.transfer
	if t.active && t.progress != nil {
		done := t.progress.Snapshot().Done
		t.progress.SetSpeed((done - t.previous) * 2)
		t.previous = done
	}
	if !p.spinning && visible && p.operation.active {
		p.spinning = true
		return p.spinner.Tick
	}
	return nil
}

func (p filePage) spin(msg spinner.TickMsg, visible bool) tea.Cmd {
	if !visible || !p.operation.active {
		p.spinning = false
		return nil
	}
	var cmd tea.Cmd
	p.spinner, cmd = p.spinner.Update(msg)
	return cmd
}

func (p filePage) confirmation(width int) ModalView {
	if p.pending == nil {
		return ModalView{}
	}
	return renderModalSpec(width, syncConfirmation(p.pending.Summary()))
}

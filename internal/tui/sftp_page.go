package tui

import (
	"context"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

type fileBrowser struct {
	client    *sftp.Client
	tunnelID  int
	hostLabel string
	browser.Model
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

func newFileBrowser() fileBrowser {
	return fileBrowser{spinner: spinner.New(
		spinner.WithSpinner(spinner.MiniDot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(theme.ColorAccent)),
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
	return filePage{
		fileBrowser: &m.files, noticeState: &m.noticeState, ctx: ctx,
		width: components.RenderWidth(m.width), height: components.RenderHeight(m.height),
	}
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
	p.frame().Fit()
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

func (p filePage) confirmation(width int) components.ModalView {
	if p.pending == nil {
		return components.ModalView{}
	}
	return components.RenderModalSpec(width, syncConfirmation(p.pending.Summary()))
}

func (p filePage) frame() browser.Frame {
	f := browser.Frame{
		Model: &p.Model, Width: p.width, Height: p.height,
		Transferring: p.transfer.active, Progress: p.transfer.progress, Direction: p.transfer.direction,
	}
	if p.operation.active {
		f.Loading = true
		f.Label, f.Spinner = p.loadingLabel, p.spinner.View()
	}
	return f
}

func (p filePage) selectedEntry() (sftp.FileEntry, bool) {
	entry, ok := p.ActivePanel().Selected()
	if !ok {
		p.setStatusMsg("No file selected")
		return sftp.FileEntry{}, false
	}
	if !sftp.ValidEntryName(entry.Name) {
		p.setStatusMsg("Invalid file name")
		return sftp.FileEntry{}, false
	}
	return entry, true
}

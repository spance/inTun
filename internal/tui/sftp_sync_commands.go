package tui

import (
	"fmt"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
)

type sftpPlanResultMsg struct {
	operationID int
	plan        sftp.SyncPlan
	err         error
}

type sftpTransferResult struct {
	id      int
	request sftp.SyncRequest
	report  sftp.TransferReport
	err     error
}

func (m filePage) planSync(request sftp.SyncRequest) tea.Cmd {
	label := "Checking destination"
	if request.Recursive {
		label = "Scanning directory"
	}
	operationID, ctx := m.begin(label)
	client := m.client
	return func() tea.Msg {
		plan, err := client.Plan(ctx, request)
		return sftpPlanResultMsg{operationID: operationID, plan: plan, err: err}
	}
}

func (m filePage) planned(msg sftpPlanResultMsg) tea.Cmd {
	if !m.operation.finish(msg.operationID) {
		return nil
	}
	if msg.err != nil {
		m.setStatusMsg(fmt.Sprintf("Cannot prepare sync: %v", msg.err))
		return nil
	}
	if msg.plan.NeedsConfirmation() {
		m.pending = &msg.plan
		return nil
	}
	return m.executeSync(msg.plan)
}

func (m filePage) executeSync(plan sftp.SyncPlan) tea.Cmd {
	summary := plan.Summary()
	if summary.Source == "" {
		m.setStatusMsg("No file selected")
		return nil
	}
	client := m.client
	if client == nil {
		m.setStatusMsg("SFTP client is not connected")
		return nil
	}
	transferID, ctx := m.transfer.start(m.ctx)
	m.transfer.direction = transferArrow(summary.SyncRequest)
	progress := sftp.NewProgressInfo(filepath.Base(summary.Source), summary.TotalBytes)
	m.transfer.progress = progress
	m.transfer.previous = 0
	return func() tea.Msg {
		report, err := client.Execute(ctx, plan, progress.Update)
		return sftpTransferResult{id: transferID, request: summary.SyncRequest, report: report, err: err}
	}
}

func (m filePage) transferred(msg sftpTransferResult) tea.Cmd {
	if !m.transfer.finish(msg.id) {
		return nil
	}
	if m.transfer.progress != nil {
		m.transfer.progress.SetActive(false)
	}
	m.notice, m.statusTicks = transferNotice(msg), 0
	if m.client == nil || msg.err != nil && msg.report.FilesCopied == 0 {
		return nil
	}
	// A directory change already in flight must win over the automatic refresh.
	if m.operation.active {
		m.needsRefresh = true
		return nil
	}
	return m.refresh()
}

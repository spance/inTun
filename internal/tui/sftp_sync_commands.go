package tui

import (
	"context"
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

func (m Model) planSync(request sftp.SyncRequest) (Model, tea.Cmd) {
	label := "Checking destination"
	if request.Recursive {
		label = "Scanning directory"
	}
	m, operationID, ctx := m.beginSFTPOperation(label)
	client := m.sftpClient
	return m, func() tea.Msg {
		plan, err := client.Plan(ctx, request)
		return sftpPlanResultMsg{operationID: operationID, plan: plan, err: err}
	}
}

func (m Model) handleSFTPPlanResult(msg sftpPlanResultMsg) (Model, tea.Cmd) {
	m, current := m.finishSFTPOperation(msg.operationID)
	if !current {
		return m, nil
	}
	if msg.err != nil {
		m.setStatusMsg(fmt.Sprintf("Cannot prepare sync: %v", msg.err))
		return m, nil
	}
	if msg.plan.NeedsConfirmation() {
		m.sftpPendingPlan = &msg.plan
		return m, nil
	}
	return m.executeSync(msg.plan)
}

func (m Model) executeSync(plan sftp.SyncPlan) (Model, tea.Cmd) {
	summary := plan.Summary()
	if summary.Source == "" {
		m.setStatusMsg("No file selected")
		return m, nil
	}
	client := m.sftpClient
	if client == nil {
		m.setStatusMsg("SFTP client is not connected")
		return m, nil
	}
	m.sftpTransferring = true
	m.sftpDirection = transferArrow(summary.SyncRequest)
	progress := sftp.NewProgressInfo(filepath.Base(summary.Source), summary.TotalBytes)
	m.sftpProgress = progress
	m.sftpPrevDone = 0
	m.sftpTransferID++
	transferID := m.sftpTransferID
	ctx, cancel := context.WithCancel(m.sftpContext())
	m.sftpCancel = cancel
	return m, func() tea.Msg {
		defer cancel()
		report, err := client.Execute(ctx, plan, progress.Update)
		return sftpTransferResult{id: transferID, request: summary.SyncRequest, report: report, err: err}
	}
}

func (m Model) handleSFTPTransferResult(msg sftpTransferResult) (Model, tea.Cmd) {
	if msg.id != m.sftpTransferID {
		return m, nil
	}
	m.sftpTransferring = false
	m.sftpCancel = nil
	if m.sftpProgress != nil {
		m.sftpProgress.SetActive(false)
	}
	if m.screen != ScreenSFTP {
		return m, nil
	}
	m.setStatusConfirm(formatTransferResult(msg))
	if m.sftpClient == nil || msg.err != nil && msg.report.FilesCopied == 0 {
		return m, nil
	}
	return m.refreshSFTPFilesCmd()
}

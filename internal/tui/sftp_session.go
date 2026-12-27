package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tunnel"
)

// Navigation and transfer each own a generation. Invalidating one does not
// stop the other, and a result is accepted at most once.
type fileJob struct {
	id     int
	active bool
	cancel context.CancelFunc
}

func (j *fileJob) start(parent context.Context) (int, context.Context) {
	j.stop()
	ctx, cancel := context.WithCancel(parent)
	j.active, j.cancel = true, cancel
	return j.id, ctx
}

func (j *fileJob) stop() {
	if j.cancel != nil {
		j.cancel()
	}
	j.id++
	j.active, j.cancel = false, nil
}

func (j *fileJob) finish(id int) bool {
	if !j.active || id != j.id {
		return false
	}
	j.stop()
	return true
}

func (p filePage) begin(label string) (int, context.Context) {
	p.loadingLabel = label
	return p.operation.start(p.ctx)
}

type sftpOpenResultMsg struct {
	operationID int
	sftp.Workspace
	tunnelID  int
	hostLabel string
	err       error
}

func (p filePage) open(snapshot tunnel.Snapshot, connect func(int) (sftp.RemoteFS, error)) tea.Cmd {
	if p.operation.active {
		p.setStatusMsg("SFTP is already opening")
		return nil
	}
	id, ctx := p.begin("Opening SFTP")
	p.setStatusMsg("Opening SFTP...")
	return func() tea.Msg {
		result := sftpOpenResultMsg{
			operationID: id, tunnelID: snapshot.ID,
			hostLabel: fmt.Sprintf("%s@%s:%s", snapshot.Endpoint.User, snapshot.Endpoint.Host, snapshot.Endpoint.Port),
		}
		if err := ctx.Err(); err != nil {
			result.err = err
			return result
		}
		fs, err := connect(snapshot.ID)
		if err != nil {
			result.err = err
			return result
		}
		result.Workspace, result.err = sftp.OpenWorkspace(ctx, fs)
		return result
	}
}

func (p filePage) opened(msg sftpOpenResultMsg) (bool, tea.Cmd) {
	if !p.operation.finish(msg.operationID) {
		if msg.Client == p.client {
			return false, nil
		}
		return false, closeFileClient(msg.Client)
	}
	p.notice.Message, p.statusTicks = "", 0
	if msg.err != nil {
		p.err = msg.err
		return false, closeFileClient(msg.Client)
	}
	p.err = nil
	p.client, p.tunnelID, p.hostLabel = msg.Client, msg.tunnelID, msg.hostLabel
	p.Focus = browser.Local
	p.Panels[browser.Local] = browser.Panel{Dir: msg.LocalDir, Entries: msg.LocalFiles}
	p.Panels[browser.Remote] = browser.Panel{Dir: msg.RemoteDir, Entries: msg.RemoteFiles}
	return true, nil
}

func (p filePage) cancelOpen() {
	if !p.operation.active || p.client != nil {
		return
	}
	p.operation.stop()
	p.notice.Message, p.statusTicks = "", 0
}

func (b *fileBrowser) detach() *sftp.Client {
	client := b.client
	b.operation.stop()
	b.transfer.stop()
	if b.transfer.progress != nil {
		b.transfer.progress.SetActive(false)
	}
	// Keep generations across visits, but release listing data and drafts.
	*b = fileBrowser{operation: b.operation, transfer: fileTransfer{fileJob: b.transfer.fileJob}, spinner: b.spinner}
	return client
}

func closeFileClient(client *sftp.Client) tea.Cmd {
	if client == nil {
		return nil
	}
	return func() tea.Msg { _ = client.CloseAfterCancel(); return nil }
}

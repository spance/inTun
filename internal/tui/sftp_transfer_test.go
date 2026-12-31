package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
)

func TestSFTPTransferErrorSetsStatus(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.screen = components.ScreenSFTP
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 100)

	m = updateModel(m, sftpTransferResult{err: fmt.Errorf("permission denied")})

	if m.files.transfer.active {
		t.Fatal("transfer should be marked complete after result")
	}
	if m.notice.Message == "" || !strings.Contains(m.notice.Message, "permission denied") {
		t.Fatalf("statusMsg = %q, want transfer error", m.notice.Message)
	}
	if !m.notice.RequireAck {
		t.Fatal("transfer result notice should wait for user confirmation")
	}
	if len(m.notice.Fields) != 2 || m.notice.Fields[0].Label != "FROM" || m.notice.Fields[1].Label != "TO" {
		t.Fatalf("statusMsg = %q, want source and target context", m.notice.Message)
	}
	if m.files.transfer.progress.Snapshot().Active {
		t.Fatal("progress should be inactive after result")
	}
}

func TestStaleSFTPTransferResultIsIgnored(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.screen = components.ScreenSFTP
	m.files.transfer.id = 2
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 100)

	m = updateModel(m, sftpTransferResult{id: 1, err: fmt.Errorf("old failure")})

	if !m.files.transfer.active {
		t.Fatal("stale transfer result should not stop the current transfer")
	}
	if m.notice.Message != "" {
		t.Fatalf("stale transfer result set statusMsg = %q", m.notice.Message)
	}
}

func TestFormatSFTPTransferMessages(t *testing.T) {
	result := sftpTransferResult{
		err:     fmt.Errorf("copy: %w", context.Canceled),
		request: sftp.SyncRequest{Direction: sftp.SyncUpload, Source: "/local/file.txt", Target: "/remote/file.txt"},
	}
	if got := transferNotice(result).Title; got != "SFTP upload cancelled" {
		t.Fatalf("cancel message = %q", got)
	}

	result.err = nil
	n := transferNotice(result)
	if n.Title != "SFTP upload complete" || n.Severity != components.ModalSuccess ||
		!strings.Contains(n.Message, "LOCAL -> REMOTE") || len(n.Fields) != 2 ||
		n.Fields[0].Value != result.request.Source || n.Fields[1].Value != result.request.Target {
		t.Fatalf("success notice = %+v", n)
	}

	result.report = sftp.TransferReport{
		SkippedCount: 2,
		Skipped: []sftp.SkippedItem{
			{Path: "/remote/link", Reason: "symbolic link"},
			{Path: "/remote/private", Reason: "permission denied"},
		},
	}
	n = transferNotice(result)
	if n.Title != "SFTP upload with skips" || n.Severity != components.ModalWarning ||
		!strings.Contains(n.Message, "Copied  0 files") || !strings.Contains(n.Message, "Skipped 2 items") || !strings.Contains(n.Message, "/remote/link: symbolic link") {
		t.Fatalf("notice should include skipped summary: %+v", n)
	}
}

func TestValidateSingleSyncSourceRejectsLocalSymlink(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "target.txt")
	if err := os.WriteFile(target, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(tmpDir, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	m := newTestModel(nil)
	m.files.Panels[browser.Local].Dir = tmpDir
	m.files.client = newSyncClient(t)
	m.screen = components.ScreenSFTP
	cmd := m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: link, Target: "remote/link.txt"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.notice.Message, "symbolic link") {
		t.Fatalf("statusMsg = %q, want symbolic link skip reason", m.notice.Message)
	}
}

func TestSFTPKeyFlowBlocksActionsDuringTransfer(t *testing.T) {
	tests := []struct {
		key       tea.KeyMsg
		fieldName string
	}{
		{key: keyMsg("s"), fieldName: "sync"},
		{key: keyMsg("r"), fieldName: "sync-dir"},
		{key: keyMsg("v"), fieldName: "preview"},
		{key: keyMsg("n"), fieldName: "rename"},
	}

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			m := newTestModel(nil)
			m.screen = components.ScreenSFTP
			m.files.transfer.active = true
			m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "file.txt", Size: 1}}
			m.files.Panels[browser.Local].Cursor.Index = 1

			m = updateModel(m, tt.key)

			if !strings.Contains(m.notice.Message, "Wait for transfer") {
				t.Fatalf("statusMsg = %q, want transfer guard", m.notice.Message)
			}
			if m.files.Drawer.Kind == browser.Rename {
				t.Fatal("rename mode should not start during transfer")
			}
			if m.files.Drawer.Kind == browser.Preview {
				t.Fatal("preview should not open during transfer")
			}
		})
	}
}

func TestSFTPStartSyncRejectsDirectoryBeforeClientUse(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	m.files.Panels[browser.Local].Cursor.Index = 1
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	m = updateModel(m, keyMsg("s"))

	if !strings.Contains(m.notice.Message, "Use [r] for directory sync") {
		t.Fatalf("statusMsg = %q, want directory sync hint", m.notice.Message)
	}
	if m.files.transfer.active {
		t.Fatal("directory selected with file sync should not start transfer")
	}
}

func TestSFTPStartSyncRejectsRemoteDirectoryBeforeClientUse(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 1
	m.files.Panels[browser.Remote].Cursor.Index = 1
	m.files.Panels[browser.Remote].Entries = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	cmd := m.filePage().startSync(false)

	if cmd != nil {
		t.Fatal("directory selected with remote file sync should not return a command")
	}
	if !strings.Contains(m.notice.Message, "Use [r] for directory sync") {
		t.Fatalf("statusMsg = %q, want directory sync hint", m.notice.Message)
	}
	if m.files.transfer.active {
		t.Fatal("remote directory selected with file sync should not start transfer")
	}
}

func TestSFTPExecuteRejectsEmptyPlan(t *testing.T) {
	m := newTestModel(nil)

	cmd := m.filePage().executeSync(sftp.SyncPlan{})

	if cmd != nil {
		t.Fatal("empty pending sync should not return a command")
	}
	if m.files.transfer.active {
		t.Fatal("empty pending sync should not enter transferring state")
	}
	if !strings.Contains(m.notice.Message, "No file selected") {
		t.Fatalf("statusMsg = %q, want no file selected", m.notice.Message)
	}
}

func TestValidateSingleSyncSourceRejectsLocalDirectoryAndMissing(t *testing.T) {
	tmpDir := t.TempDir()
	childDir := filepath.Join(tmpDir, "child")
	if err := os.Mkdir(childDir, 0755); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.files.client = newSyncClient(t)
	m.screen = components.ScreenSFTP
	cmd := m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: filepath.Join(tmpDir, "missing"), Target: "remote/missing"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.notice.Message, "source no longer exists") {
		t.Fatalf("missing source status=%q, want rejection", m.notice.Message)
	}

	cmd = m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: childDir, Target: "remote/child"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.notice.Message, "skipped non-regular file: directory") {
		t.Fatalf("directory source status=%q, want non-regular rejection", m.notice.Message)
	}
}

func TestSFTPRecursiveConfirmRejectsInvalidSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0

	cmd := m.filePage().startSync(true)
	if cmd != nil {
		t.Fatal("missing recursive selection should not return a command")
	}
	if !strings.Contains(m.notice.Message, "No file selected") {
		t.Fatalf("statusMsg = %q, want no file selected", m.notice.Message)
	}

	m.notice.Message = ""
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "file.txt"}}
	m.files.Panels[browser.Local].Cursor.Index = 1
	cmd = m.filePage().startSync(true)
	if cmd != nil {
		t.Fatal("file recursive sync should not return a command")
	}
	if !strings.Contains(m.notice.Message, "Use [s] for file sync") {
		t.Fatalf("statusMsg = %q, want file sync hint", m.notice.Message)
	}
}

func TestSFTPExitDuringTransferCancelsAndLeavesSFTP(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.transfer.active = true
	cancelled := false
	m.files.transfer.cancel = func() { cancelled = true }

	m = updateModel(m, keyMsg("q"))

	if !cancelled {
		t.Fatal("exit should cancel the active transfer")
	}
	if m.files.transfer.active {
		t.Fatal("exit should clear transferring state after synchronous cancellation")
	}
	if m.screen != components.ScreenMain {
		t.Fatal("exit should return to main screen")
	}
}

func TestStaleSFTPTransferResultKeepsTickAlive(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.notice.Message = "visible"
	m.statusTicks = 1
	m.files.transfer.id = 2
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 1)

	m = updateModel(m, sftpTransferResult{id: 1, err: context.Canceled, request: sftp.SyncRequest{Direction: sftp.SyncDownload}})
	updated, cmd := m.Update(tickMsg{})
	m = updated.(Model)

	if !m.files.transfer.active {
		t.Fatal("stale transfer result should not stop the current transfer")
	}
	if m.notice.Message != "" {
		t.Fatal("tick should continue processing status countdown after stale result")
	}
	if cmd == nil {
		t.Fatal("tick should continue scheduling the next tick after stale result")
	}
}

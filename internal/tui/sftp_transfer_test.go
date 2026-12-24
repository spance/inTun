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
)

func TestSFTPTransferErrorSetsStatus(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.screen = ScreenSFTP
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 100)

	m = updateModel(m, sftpTransferResult{err: fmt.Errorf("permission denied")})

	if m.files.transfer.active {
		t.Fatal("transfer should be marked complete after result")
	}
	if m.statusMsg == "" || !strings.Contains(m.statusMsg, "permission denied") {
		t.Fatalf("statusMsg = %q, want transfer error", m.statusMsg)
	}
	if !m.statusConfirm {
		t.Fatal("transfer result notice should wait for user confirmation")
	}
	if !strings.Contains(m.statusMsg, "FROM:") || !strings.Contains(m.statusMsg, "TO:") {
		t.Fatalf("statusMsg = %q, want source and target context", m.statusMsg)
	}
	if m.files.transfer.progress.Snapshot().Active {
		t.Fatal("progress should be inactive after result")
	}
}

func TestStaleSFTPTransferResultIsIgnored(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.screen = ScreenSFTP
	m.files.transfer.id = 2
	m.files.transfer.active = true
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 100)

	m = updateModel(m, sftpTransferResult{id: 1, err: fmt.Errorf("old failure")})

	if !m.files.transfer.active {
		t.Fatal("stale transfer result should not stop the current transfer")
	}
	if m.statusMsg != "" {
		t.Fatalf("stale transfer result set statusMsg = %q", m.statusMsg)
	}
}

func TestFormatSFTPTransferMessages(t *testing.T) {
	result := sftpTransferResult{
		err:     fmt.Errorf("copy: %w", context.Canceled),
		request: sftp.SyncRequest{Direction: sftp.SyncUpload, Source: "/local/file.txt", Target: "/remote/file.txt"},
	}
	if got := formatTransferResult(result); got != "SFTP upload cancelled" {
		t.Fatalf("cancel message = %q", got)
	}

	result.err = nil
	got := formatTransferResult(result)
	if !strings.Contains(got, "SFTP upload complete") || !strings.Contains(got, "FROM: /local/file.txt") || !strings.Contains(got, "TO: /remote/file.txt") {
		t.Fatalf("success message = %q", got)
	}

	result.report = sftp.TransferReport{
		SkippedCount: 2,
		Skipped: []sftp.SkippedItem{
			{Path: "/remote/link", Reason: "symbolic link"},
			{Path: "/remote/private", Reason: "permission denied"},
		},
	}
	got = formatTransferResult(result)
	if !strings.Contains(got, "finished with skips: 0 file(s) copied") || !strings.Contains(got, "Skipped 2 item(s)") || !strings.Contains(got, "/remote/link: symbolic link") {
		t.Fatalf("success message should include skipped summary: %q", got)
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
	m.files.panels[local].dir = tmpDir
	m.files.client = newSyncClient(t)
	m.screen = ScreenSFTP
	cmd := m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: link, Target: "remote/link.txt"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.statusMsg, "symbolic link") {
		t.Fatalf("statusMsg = %q, want symbolic link skip reason", m.statusMsg)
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
			m.screen = ScreenSFTP
			m.files.transfer.active = true
			m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt", Size: 1}}
			m.files.panels[local].cursor.index = 1

			m = updateModel(m, tt.key)

			if !strings.Contains(m.statusMsg, "Wait for transfer") {
				t.Fatalf("statusMsg = %q, want transfer guard", m.statusMsg)
			}
			if m.files.drawer.kind == renameDrawer {
				t.Fatal("rename mode should not start during transfer")
			}
			if m.files.drawer.kind == previewDrawer {
				t.Fatal("preview should not open during transfer")
			}
		})
	}
}

func TestSFTPStartSyncRejectsDirectoryBeforeClientUse(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].cursor.index = 1
	m.files.panels[local].files = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	m = updateModel(m, keyMsg("s"))

	if !strings.Contains(m.statusMsg, "Use [r] for directory sync") {
		t.Fatalf("statusMsg = %q, want directory sync hint", m.statusMsg)
	}
	if m.files.transfer.active {
		t.Fatal("directory selected with file sync should not start transfer")
	}
}

func TestSFTPStartSyncRejectsRemoteDirectoryBeforeClientUse(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 1
	m.files.panels[remote].cursor.index = 1
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	cmd := m.filePage().startSync(false)

	if cmd != nil {
		t.Fatal("directory selected with remote file sync should not return a command")
	}
	if !strings.Contains(m.statusMsg, "Use [r] for directory sync") {
		t.Fatalf("statusMsg = %q, want directory sync hint", m.statusMsg)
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
	if !strings.Contains(m.statusMsg, "No file selected") {
		t.Fatalf("statusMsg = %q, want no file selected", m.statusMsg)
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
	m.screen = ScreenSFTP
	cmd := m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: filepath.Join(tmpDir, "missing"), Target: "remote/missing"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.statusMsg, "source no longer exists") {
		t.Fatalf("missing source status=%q, want rejection", m.statusMsg)
	}

	cmd = m.filePage().planSync(sftp.SyncRequest{Direction: sftp.SyncUpload, Source: childDir, Target: "remote/child"})
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.statusMsg, "skipped non-regular file: directory") {
		t.Fatalf("directory source status=%q, want non-regular rejection", m.statusMsg)
	}
}

func TestSFTPRecursiveConfirmRejectsInvalidSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0

	cmd := m.filePage().startSync(true)
	if cmd != nil {
		t.Fatal("missing recursive selection should not return a command")
	}
	if !strings.Contains(m.statusMsg, "No file selected") {
		t.Fatalf("statusMsg = %q, want no file selected", m.statusMsg)
	}

	m.statusMsg = ""
	m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt"}}
	m.files.panels[local].cursor.index = 1
	cmd = m.filePage().startSync(true)
	if cmd != nil {
		t.Fatal("file recursive sync should not return a command")
	}
	if !strings.Contains(m.statusMsg, "Use [s] for file sync") {
		t.Fatalf("statusMsg = %q, want file sync hint", m.statusMsg)
	}
}

func TestSFTPExitDuringTransferCancelsAndLeavesSFTP(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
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
	if m.screen != ScreenMain {
		t.Fatal("exit should return to main screen")
	}
}

func TestStaleSFTPTransferResultKeepsTickAlive(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.statusMsg = "visible"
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
	if m.statusMsg != "" {
		t.Fatal("tick should continue processing status countdown after stale result")
	}
	if cmd == nil {
		t.Fatal("tick should continue scheduling the next tick after stale result")
	}
}

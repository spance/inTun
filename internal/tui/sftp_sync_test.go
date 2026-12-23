package tui

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/internal/sftp"
)

// Keep both sides of the real transfer engine on disk without an SSH server.
type syncTestRemote struct{ *os.Root }

func newSyncClient(t *testing.T) *sftp.Client {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if err := root.Mkdir("remote", 0700); err != nil {
		t.Fatal(err)
	}
	return sftp.NewClient(syncTestRemote{root})
}

func (r syncTestRemote) Getwd() (string, error)                  { return "remote", nil }
func (r syncTestRemote) Open(name string) (io.ReadCloser, error) { return r.Root.Open(name) }
func (r syncTestRemote) Create(name string) (io.WriteCloser, error) {
	return r.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
}
func (r syncTestRemote) MkdirAll(name string) error        { return r.Root.MkdirAll(name, 0700) }
func (r syncTestRemote) PosixRename(old, new string) error { return r.Rename(old, new) }
func (r syncTestRemote) HasExtension(name string) (string, bool) {
	return "1", name == "posix-rename@openssh.com"
}
func (r syncTestRemote) ReadDirContext(ctx context.Context, name string) ([]os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, err := r.Root.Open(name)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return dir.Readdir(-1)
}

func syncTestModel(t *testing.T) Model {
	t.Helper()
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.sftpLocalDir = t.TempDir()
	m.sftpRemoteDir = "remote"
	m.sftpClient = newSyncClient(t)
	m.sftpCursor = [2]int{1, 1}
	return m
}

func TestSFTPFileSyncRoundTripAndOverwriteDecisions(t *testing.T) {
	m := syncTestModel(t)
	path := filepath.Join(m.sftpLocalDir, "file")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	m.sftpLocalFiles = []sftp.FileEntry{{Name: "file"}}
	updated, cmd := m.Update(keyMsg("s"))
	m = runCommandChain(t, updated.(Model), cmd)
	if m.sftpPendingPlan != nil || !m.statusConfirm || !strings.Contains(m.statusMsg, "upload complete") || len(m.sftpRemoteFiles) != 1 {
		t.Fatalf("new file should transfer directly and refresh: %q remote=%+v", m.statusMsg, m.sftpRemoteFiles)
	}
	m = updateModel(m, keyEnter())
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, cmd = m.Update(keyMsg("s"))
	m = runCommandChain(t, updated.(Model), cmd)
	assertSyncPrompt(t, m, "LOCAL -> REMOTE  UPLOAD", "OVERWRITE FILE", "remote/file")
	m = updateModel(m, keyEsc())
	if m.sftpPendingPlan != nil || m.sftpTransferring || m.screen != ScreenSFTP {
		t.Fatal("cancel should dismiss only the confirmation")
	}
	if got, err := m.sftpClient.Preview(t.Context(), "remote/file"); err != nil || got != "original" {
		t.Fatalf("cancelled upload changed destination: %q err=%v", got, err)
	}

	m = updateModel(m, keyTab())
	m.sftpCursor[1] = 1
	updated, cmd = m.Update(keyMsg("s"))
	m = runCommandChain(t, updated.(Model), cmd)
	assertSyncPrompt(t, m, "REMOTE -> LOCAL  DOWNLOAD", "OVERWRITE FILE", "remote/file")
	if got, err := os.ReadFile(path); err != nil || string(got) != "changed" {
		t.Fatal("download wrote before approval")
	}
	updated, cmd = m.Update(keyEnter())
	m = updated.(Model)
	if !m.sftpTransferring || m.sftpPendingPlan != nil || cmd == nil {
		t.Fatal("approval did not dispatch the pending download")
	}
	m = runCommandChain(t, m, cmd)
	if got, err := os.ReadFile(path); err != nil || string(got) != "original" || !m.statusConfirm || !strings.Contains(m.statusMsg, "download complete") {
		t.Fatalf("download: %q err=%v result=%q", got, err, m.statusMsg)
	}
}

func TestSFTPDirectoryPlanConfirmationAndStaleResults(t *testing.T) {
	m := syncTestModel(t)
	dir := filepath.Join(m.sftpLocalDir, "dir")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m.sftpLocalFiles = []sftp.FileEntry{{Name: "dir", IsDir: true}}
	updated, cmd := m.Update(keyMsg("r"))
	m = runCommandChain(t, updated.(Model), cmd)
	assertSyncPrompt(t, m, "Confirm Directory Sync", "LOCAL -> REMOTE  UPLOAD", "remote/dir")
	m = updateModel(m, keyEsc())
	if m.sftpPendingPlan != nil || m.sftpTransferring {
		t.Fatal("cancel did not discard the plan")
	}

	updated, cmd = m.Update(keyMsg("r"))
	m = runCommandChain(t, updated.(Model), cmd)
	if err := os.WriteFile(filepath.Join(dir, "late"), []byte("not planned"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, cmd = m.Update(keyEnter())
	m = runCommandChain(t, updated.(Model), cmd)
	if !m.statusConfirm || !strings.Contains(m.statusMsg, "upload complete") {
		t.Fatal(m.statusMsg)
	}
	if files, err := m.sftpClient.ReadRemoteDir(t.Context(), "remote/dir"); err != nil || len(files) != 0 {
		t.Fatalf("rescanned after confirmation: %v err=%v", files, err)
	}
	m = updateModel(m, keyEnter())
	m.sftpCursor[0] = 1
	updated, cmd = m.Update(keyMsg("r"))
	stale := cmd()
	updated, closeCmd := updated.Update(keyEsc())
	m = runCommandChain(t, updated.(Model), closeCmd)
	m = updateModel(m, stale)
	if m.sftpPendingPlan != nil || m.sftpTransferring || m.screen != ScreenMain {
		t.Fatal("stale plan reopened the session")
	}
}

func assertSyncPrompt(t *testing.T, m Model, labels ...string) {
	t.Helper()
	if m.sftpPendingPlan == nil || m.sftpTransferring {
		t.Fatalf("expected a pending plan: %q", m.statusMsg)
	}
	dialog := stripANSI(m.renderStatusOverlay(120).content)
	for _, label := range append(labels, "SOURCE:", "DESTINATION:", "[Esc] Cancel") {
		if !strings.Contains(dialog, label) {
			t.Errorf("missing %q in %q", label, dialog)
		}
	}
}

func TestSyncConfirmationShowsDestinationAndConflicts(t *testing.T) {
	plan := sftp.PlanSummary{
		SyncRequest: sftp.SyncRequest{Direction: sftp.SyncDownload, Source: "/remote/project", Target: "/local/project", Recursive: true},
		Overwrites:  sftp.OverwriteReport{Count: 2, Items: []sftp.ExistingItem{{Path: "/local/project/existing.txt", Kind: "file"}}},
		Preflight:   sftp.TransferReport{SkippedCount: 3},
	}
	spec := syncConfirmation(plan)
	if spec.Severity != ModalDanger || spec.Actions[0].Label != "Overwrite" {
		t.Fatal("missing overwrite warning")
	}
	if len(spec.Fields) != 2 || spec.Fields[0].Value != "REMOTE  /remote/project" || spec.Fields[1].Value != "LOCAL  /local/project" {
		t.Fatalf("ambiguous endpoints: %+v", spec.Fields)
	}
	body := strings.Join(spec.Body, "\n")
	for _, want := range []string{"REMOTE -> LOCAL  DOWNLOAD", "OVERWRITE: 2", "existing.txt: file", "1 more", "SKIP: 3"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in %q", want, body)
		}
	}
}

package tui

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
)

// Keep both sides of the real transfer engine on disk without an SSH server.
type syncTestRemote struct{ *os.Root }

func newSyncClient(t *testing.T) *sftp.Client {
	t.Helper()
	return sftp.NewClient(newSyncRemote(t))
}

func newSyncRemote(t *testing.T) syncTestRemote {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if err := root.Mkdir("remote", 0700); err != nil {
		t.Fatal(err)
	}
	return syncTestRemote{root}
}

func (r syncTestRemote) Getwd() (string, error)                  { return "remote", nil }
func (r syncTestRemote) Open(name string) (io.ReadCloser, error) { return r.Root.Open(name) }
func (r syncTestRemote) CreateExclusive(name string) (sftp.UploadFile, error) {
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
	m.screen = components.ScreenSFTP
	m.files.Panels[browser.Local].Dir = t.TempDir()
	m.files.Panels[browser.Remote].Dir = "remote"
	m.files.client = newSyncClient(t)
	m.files.Panels[browser.Local].Cursor.Index, m.files.Panels[browser.Remote].Cursor.Index = 1, 1
	return m
}

func TestSFTPFileSyncRoundTripAndOverwriteDecisions(t *testing.T) {
	m := syncTestModel(t)
	path := filepath.Join(m.files.Panels[browser.Local].Dir, "file")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "file"}}
	updated, cmd := m.Update(keyMsg("s"))
	m = runCommandChain(t, updated.(Model), cmd)
	if m.files.pending != nil || !m.notice.RequireAck || !strings.Contains(m.notice.Message, "upload complete") || len(m.files.Panels[browser.Remote].Entries) != 1 {
		t.Fatalf("new file should transfer directly and refresh: %q remote=%+v", m.notice.Message, m.files.Panels[browser.Remote].Entries)
	}
	m = updateModel(m, keyEnter())
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, cmd = m.Update(keyMsg("s"))
	m = runCommandChain(t, updated.(Model), cmd)
	assertSyncPrompt(t, m, "LOCAL -> REMOTE  UPLOAD", "OVERWRITE FILE", "remote/file")
	assertCompactOverwrite(t, m, "LOCAL -> REMOTE  UPLOAD")
	m = updateModel(m, keyEsc())
	if m.files.pending != nil || m.files.transfer.active || m.screen != components.ScreenSFTP {
		t.Fatal("cancel should dismiss only the confirmation")
	}
	if got, err := m.files.client.Preview(t.Context(), "remote/file"); err != nil || got != "original" {
		t.Fatalf("cancelled upload changed destination: %q err=%v", got, err)
	}

	m = updateModel(m, keyTab())
	m.files.Panels[browser.Remote].Cursor.Index = 1
	updated, cmd = m.Update(keyMsg("s"))
	m = runCommandChain(t, updated.(Model), cmd)
	assertSyncPrompt(t, m, "REMOTE -> LOCAL  DOWNLOAD", "OVERWRITE FILE", "remote/file")
	assertCompactOverwrite(t, m, "REMOTE -> LOCAL  DOWNLOAD")
	if got, err := os.ReadFile(path); err != nil || string(got) != "changed" {
		t.Fatal("download wrote before approval")
	}
	updated, cmd = m.Update(keyEnter())
	m = updated.(Model)
	if !m.files.transfer.active || m.files.pending != nil || cmd == nil {
		t.Fatal("approval did not dispatch the pending download")
	}
	m = runCommandChain(t, m, cmd)
	if got, err := os.ReadFile(path); err != nil || string(got) != "original" || !m.notice.RequireAck || !strings.Contains(m.notice.Message, "download complete") {
		t.Fatalf("download: %q err=%v result=%q", got, err, m.notice.Message)
	}
}

func TestSFTPDirectoryPlanConfirmationAndStaleResults(t *testing.T) {
	m := syncTestModel(t)
	dir := filepath.Join(m.files.Panels[browser.Local].Dir, "dir")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "dir", IsDir: true}}
	updated, cmd := m.Update(keyMsg("r"))
	m = runCommandChain(t, updated.(Model), cmd)
	assertSyncPrompt(t, m, "Confirm Directory Sync", "LOCAL -> REMOTE  UPLOAD", "remote/dir")
	m = updateModel(m, keyEsc())
	if m.files.pending != nil || m.files.transfer.active {
		t.Fatal("cancel did not discard the plan")
	}

	updated, cmd = m.Update(keyMsg("r"))
	m = runCommandChain(t, updated.(Model), cmd)
	if err := os.WriteFile(filepath.Join(dir, "late"), []byte("not planned"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, cmd = m.Update(keyEnter())
	m = runCommandChain(t, updated.(Model), cmd)
	if !m.notice.RequireAck || !strings.Contains(m.notice.Message, "upload complete") {
		t.Fatal(m.notice.Message)
	}
	if files, err := m.files.client.ReadRemoteDir(t.Context(), "remote/dir"); err != nil || len(files) != 0 {
		t.Fatalf("rescanned after confirmation: %v err=%v", files, err)
	}
	m = updateModel(m, keyEnter())
	m.files.Panels[browser.Local].Cursor.Index = 1
	updated, cmd = m.Update(keyMsg("r"))
	stale := cmd()
	updated, closeCmd := updated.Update(keyEsc())
	m = runCommandChain(t, updated.(Model), closeCmd)
	m = updateModel(m, stale)
	if m.files.pending != nil || m.files.transfer.active || m.screen != components.ScreenMain {
		t.Fatal("stale plan reopened the session")
	}
}

func assertCompactOverwrite(t *testing.T, m Model, direction string) {
	t.Helper()
	m.resize(32, 8)
	body := checkedPage(t, m)
	for _, label := range []string{"Confirm Overwrite", direction, "Enter Overwrite", "Esc Cancel"} {
		if !strings.Contains(body, label) {
			t.Fatalf("missing %q in narrow confirmation:\n%s", label, body)
		}
	}
	m = updateModel(m, keyPgDown())
	if page := checkedPage(t, m); page == body || !strings.Contains(page, "Enter Overwrite") || m.files.pending == nil {
		t.Fatalf("scrolling changed the confirmation or hid its actions:\n%s", page)
	}
}

func assertSyncPrompt(t *testing.T, m Model, labels ...string) {
	t.Helper()
	if m.files.pending == nil || m.files.transfer.active {
		t.Fatalf("expected a pending plan: %q", m.notice.Message)
	}
	dialog := stripANSI(m.renderStatusOverlay(120).Content)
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
	if spec.Severity != components.ModalDanger || spec.Actions[0].Label != "Overwrite" {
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

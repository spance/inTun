package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
)

func TestSFTPKeyFlowSwitchesFocusAndMovesOnlyActivePanel(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "local.txt"}}
	m.files.Panels[browser.Remote].Entries = []sftp.FileEntry{{Name: "remote.txt"}}
	m.files.Focus = 0

	m = updateModel(m, keyTab())
	if m.files.Focus != 1 {
		t.Fatalf("Tab should switch focus to remote panel, got %d", m.files.Focus)
	}

	m = updateModel(m, keyDown())
	if m.files.Panels[browser.Remote].Cursor.Index != 1 {
		t.Fatalf("remote cursor = %d, want 1", m.files.Panels[browser.Remote].Cursor.Index)
	}
	if m.files.Panels[browser.Local].Cursor.Index != 0 {
		t.Fatalf("local cursor should not move while remote is focused, got %d", m.files.Panels[browser.Local].Cursor.Index)
	}
}

func TestSFTPEnterDirNavigatesLocalDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	childDir := filepath.Join(tmpDir, "child")
	if err := os.Mkdir(childDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(childDir, "inside.txt"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	m.files.Panels[browser.Local].Dir = tmpDir
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "child", IsDir: true}}
	m.files.Panels[browser.Local].Cursor.Index = 1

	cmd := m.filePage().enterDir()
	m = runCommandChain(t, m, cmd)

	if m.files.Panels[browser.Local].Dir != childDir {
		t.Fatalf("sftpLocalDir = %q, want %q", m.files.Panels[browser.Local].Dir, childDir)
	}
	if len(m.files.Panels[browser.Local].Entries) != 1 || m.files.Panels[browser.Local].Entries[0].Name != "inside.txt" {
		t.Fatalf("local files = %#v, want inside.txt", m.files.Panels[browser.Local].Entries)
	}
	if m.files.Panels[browser.Local].Cursor.Index != 0 || m.files.Panels[browser.Local].Cursor.Offset != 0 {
		t.Fatalf("cursor/scroll = %d/%d, want reset", m.files.Panels[browser.Local].Cursor.Index, m.files.Panels[browser.Local].Cursor.Offset)
	}
}

func TestSFTPEnterDirRejectsFileSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "file.txt"}}
	m.files.Panels[browser.Local].Cursor.Index = 1

	m.filePage().enterDir()

	if !strings.Contains(m.notice.Message, "preview") {
		t.Fatalf("statusMsg = %q, want preview hint", m.notice.Message)
	}
}

func TestSFTPNavigateToCancelledContext(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m.cancelCtx = ctx

	cmd := m.filePage().navigate(m.files.Focus, t.TempDir())
	m = runCommandChain(t, m, cmd)

	if !strings.Contains(m.notice.Message, "cancelled") {
		t.Fatalf("statusMsg = %q, want cancelled", m.notice.Message)
	}
}

func TestSFTPRenameInputEditsAndEscCancels(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Drawer.Kind = browser.Rename
	m.files.Drawer.Text = "old"

	m = updateModel(m, keyMsg("x"))
	if m.files.Drawer.Text != "oldx" {
		t.Fatalf("rename input = %q, want oldx", m.files.Drawer.Text)
	}

	m = updateModel(m, keyBackspace())
	if m.files.Drawer.Text != "old" {
		t.Fatalf("rename input after backspace = %q, want old", m.files.Drawer.Text)
	}

	m = updateModel(m, keyEsc())
	if (m.files.Drawer.Kind == browser.Rename) || m.files.Drawer.Text != "" {
		t.Fatalf("Esc should cancel rename input, renaming=%v input=%q", (m.files.Drawer.Kind == browser.Rename), m.files.Drawer.Text)
	}
}

func TestSFTPPreviewLocalTextAndBinary(t *testing.T) {
	tmpDir := t.TempDir()
	textFile := filepath.Join(tmpDir, "text.txt")
	if err := os.WriteFile(textFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	binaryFile := filepath.Join(tmpDir, "binary.bin")
	if err := os.WriteFile(binaryFile, []byte{'a', 0, 'b'}, 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	m.files.Panels[browser.Local].Dir = tmpDir
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "text.txt"}, {Name: "binary.bin"}}
	m.files.Panels[browser.Local].Cursor.Index = 1

	cmd := m.filePage().previewFile()
	m = runCommandChain(t, m, cmd)
	if !(m.files.Drawer.Kind == browser.Preview) || m.files.Drawer.Text != "hello" {
		t.Fatalf("text preview = %q previewing=%v, want hello true", m.files.Drawer.Text, (m.files.Drawer.Kind == browser.Preview))
	}

	m.files.Panels[browser.Local].Cursor.Index = 2
	cmd = m.filePage().previewFile()
	m = runCommandChain(t, m, cmd)
	if m.files.Drawer.Text != "[binary file]" {
		t.Fatalf("binary preview = %q, want binary marker", m.files.Drawer.Text)
	}
}

func TestSFTPPreviewRejectsDirectoryAndMissingSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	m.filePage().previewFile()
	if !strings.Contains(m.notice.Message, "No file selected") {
		t.Fatalf("statusMsg = %q, want no selection", m.notice.Message)
	}

	m.notice.Message = ""
	m.files.Panels[browser.Local].Cursor.Index = 1
	m.filePage().previewFile()
	if !strings.Contains(m.notice.Message, "Cannot preview a directory") {
		t.Fatalf("statusMsg = %q, want directory rejection", m.notice.Message)
	}
}

func TestSFTPConfirmRenameLocalSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, "old.txt")
	if err := os.WriteFile(oldPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "note.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Focus = 0
	m.files.Panels[browser.Local].Dir = tmpDir
	previous := []sftp.FileEntry{{Name: "note.txt"}, {Name: "old.txt"}}
	m.files.Panels[browser.Local].Entries = previous
	m.files.Panels[browser.Local].Cursor.Index = 2
	m.files.Drawer.Kind = browser.Rename
	m.files.Drawer.Text = "new.txt"

	cmd := m.filePage().confirmRename()
	m = runCommandChain(t, m, cmd)

	if _, err := os.Stat(filepath.Join(tmpDir, "new.txt")); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}
	if selected, ok := m.files.Panels[browser.Local].Selected(); !ok || selected.Name != "new.txt" || previous[1].Name != "old.txt" {
		t.Fatalf("rename changed the previous listing or lost selection: %v, %v", previous, selected)
	}
	if (m.files.Drawer.Kind == browser.Rename) || m.files.Drawer.Text != "" {
		t.Fatalf("rename state not cleared: renaming=%v input=%q", (m.files.Drawer.Kind == browser.Rename), m.files.Drawer.Text)
	}
}

func TestValidateRenameNameRejectsPaths(t *testing.T) {
	for _, name := range []string{"../x", "dir/file", `dir\file`, ".", "..", " padded"} {
		if err := validateRenameName(name); err == nil {
			t.Fatalf("validateRenameName(%q) should reject invalid file names", name)
		}
	}
	if err := validateRenameName("renamed.txt"); err != nil {
		t.Fatalf("validateRenameName valid name returned %v", err)
	}
}

func TestSFTPConfirmRenameRejectsPathInput(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, "old.txt")
	if err := os.WriteFile(oldPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = components.ScreenSFTP
	m.files.Panels[browser.Local].Dir = tmpDir
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "old.txt"}}
	m.files.Panels[browser.Local].Cursor.Index = 1
	m.files.Focus = 0
	m.files.Drawer.Kind = browser.Rename
	m.files.Drawer.Text = "../moved.txt"

	m.filePage().confirmRename()

	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("original file should remain after invalid rename: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "..", "moved.txt")); err == nil {
		t.Fatal("invalid rename should not move file outside current directory")
	}
	if !strings.Contains(m.notice.Message, "path separators") {
		t.Fatalf("statusMsg = %q, want path separator error", m.notice.Message)
	}
}

func TestRemoteRenameRefreshConflictAndCancellation(t *testing.T) {
	remote := newSyncRemote(t)
	for _, name := range []string{"old", "occupied"} {
		if err := remote.WriteFile("remote/"+name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := newTestModel(nil)
	defer m.Close()
	m.screen = components.ScreenSFTP
	m.files.client = sftp.NewClient(remote)
	m.files.Panels[browser.Local].Dir = t.TempDir()
	m.files.Panels[browser.Remote].Dir = "remote"
	m.files.Focus = browser.Remote
	page := m.filePage()
	cmd := page.rename(browser.Remote, "remote/old", "remote/new")
	m = runCommandChain(t, m, cmd)
	if entry, ok := m.files.ActivePanel().Selected(); !ok || entry.Name != "new" {
		t.Fatal("remote refresh lost the renamed file")
	}
	cmd = m.filePage().rename(browser.Remote, "remote/new", "remote/occupied")
	m = runCommandChain(t, m, cmd)
	if !strings.Contains(m.notice.Message, "Rename failed") {
		t.Fatalf("missing conflict: %s", m.notice.Message)
	}
	if data, err := remote.ReadFile("remote/occupied"); err != nil || string(data) != "occupied" {
		t.Fatal("destination was changed")
	}

	cmd = m.filePage().rename(browser.Remote, "remote/new", "remote/cancelled")
	m.files.operation.stop()
	late := cmd().(sftpRenameResultMsg)
	if late.err == nil || m.filePage().renamed(late) != nil || m.files.operation.active {
		t.Fatal("cancelled rename started a refresh")
	}
	if _, err := remote.Stat("remote/new"); err != nil {
		t.Fatal("cancelled rename moved the file")
	}
}

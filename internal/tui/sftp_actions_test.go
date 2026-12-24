package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/internal/sftp"
)

func TestSFTPKeyFlowSwitchesFocusAndMovesOnlyActivePanel(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.panels[local].files = []sftp.FileEntry{{Name: "local.txt"}}
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "remote.txt"}}
	m.files.focus = 0

	m = updateModel(m, keyTab())
	if m.files.focus != 1 {
		t.Fatalf("Tab should switch focus to remote panel, got %d", m.files.focus)
	}

	m = updateModel(m, keyDown())
	if m.files.panels[remote].cursor.index != 1 {
		t.Fatalf("remote cursor = %d, want 1", m.files.panels[remote].cursor.index)
	}
	if m.files.panels[local].cursor.index != 0 {
		t.Fatalf("local cursor should not move while remote is focused, got %d", m.files.panels[local].cursor.index)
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
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "child", IsDir: true}}
	m.files.panels[local].cursor.index = 1

	cmd := m.filePage().enterDir()
	m = runCommandChain(t, m, cmd)

	if m.files.panels[local].dir != childDir {
		t.Fatalf("sftpLocalDir = %q, want %q", m.files.panels[local].dir, childDir)
	}
	if len(m.files.panels[local].files) != 1 || m.files.panels[local].files[0].Name != "inside.txt" {
		t.Fatalf("local files = %#v, want inside.txt", m.files.panels[local].files)
	}
	if m.files.panels[local].cursor.index != 0 || m.files.panels[local].cursor.offset != 0 {
		t.Fatalf("cursor/scroll = %d/%d, want reset", m.files.panels[local].cursor.index, m.files.panels[local].cursor.offset)
	}
}

func TestSFTPEnterDirRejectsFileSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt"}}
	m.files.panels[local].cursor.index = 1

	m.filePage().enterDir()

	if !strings.Contains(m.statusMsg, "preview") {
		t.Fatalf("statusMsg = %q, want preview hint", m.statusMsg)
	}
}

func TestSFTPNavigateToCancelledContext(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m.cancelCtx = ctx

	cmd := m.filePage().navigate(m.files.focus, t.TempDir())
	m = runCommandChain(t, m, cmd)

	if !strings.Contains(m.statusMsg, "cancelled") {
		t.Fatalf("statusMsg = %q, want cancelled", m.statusMsg)
	}
}

func TestSFTPRenameInputEditsAndEscCancels(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "old"

	m = updateModel(m, keyMsg("x"))
	if m.files.drawer.text != "oldx" {
		t.Fatalf("rename input = %q, want oldx", m.files.drawer.text)
	}

	m = updateModel(m, keyBackspace())
	if m.files.drawer.text != "old" {
		t.Fatalf("rename input after backspace = %q, want old", m.files.drawer.text)
	}

	m = updateModel(m, keyEsc())
	if (m.files.drawer.kind == renameDrawer) || m.files.drawer.text != "" {
		t.Fatalf("Esc should cancel rename input, renaming=%v input=%q", (m.files.drawer.kind == renameDrawer), m.files.drawer.text)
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
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "text.txt"}, {Name: "binary.bin"}}
	m.files.panels[local].cursor.index = 1

	cmd := m.filePage().previewFile()
	m = runCommandChain(t, m, cmd)
	if !(m.files.drawer.kind == previewDrawer) || m.files.drawer.text != "hello" {
		t.Fatalf("text preview = %q previewing=%v, want hello true", m.files.drawer.text, (m.files.drawer.kind == previewDrawer))
	}

	m.files.panels[local].cursor.index = 2
	cmd = m.filePage().previewFile()
	m = runCommandChain(t, m, cmd)
	if m.files.drawer.text != "[binary file]" {
		t.Fatalf("binary preview = %q, want binary marker", m.files.drawer.text)
	}
}

func TestSFTPPreviewRejectsDirectoryAndMissingSelection(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].files = []sftp.FileEntry{{Name: "dir", IsDir: true}}

	m.filePage().previewFile()
	if !strings.Contains(m.statusMsg, "No file selected") {
		t.Fatalf("statusMsg = %q, want no selection", m.statusMsg)
	}

	m.statusMsg = ""
	m.files.panels[local].cursor.index = 1
	m.filePage().previewFile()
	if !strings.Contains(m.statusMsg, "Cannot preview a directory") {
		t.Fatalf("statusMsg = %q, want directory rejection", m.statusMsg)
	}
}

func TestSFTPConfirmRenameLocalSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, "old.txt")
	if err := os.WriteFile(oldPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.files.focus = 0
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "old.txt"}}
	m.files.panels[local].cursor.index = 1
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "new.txt"

	cmd := m.filePage().confirmRename()
	m = runCommandChain(t, m, cmd)

	if _, err := os.Stat(filepath.Join(tmpDir, "new.txt")); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}
	if (m.files.drawer.kind == renameDrawer) || m.files.drawer.text != "" {
		t.Fatalf("rename state not cleared: renaming=%v input=%q", (m.files.drawer.kind == renameDrawer), m.files.drawer.text)
	}
}

func TestReadPreviewBytesLimitsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 8192)), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := readPreviewBytes(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 4096 {
		t.Fatalf("preview length = %d, want 4096", len(data))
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
	m.screen = ScreenSFTP
	m.files.panels[local].dir = tmpDir
	m.files.panels[local].files = []sftp.FileEntry{{Name: "old.txt"}}
	m.files.panels[local].cursor.index = 1
	m.files.focus = 0
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "../moved.txt"

	m.filePage().confirmRename()

	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("original file should remain after invalid rename: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "..", "moved.txt")); err == nil {
		t.Fatal("invalid rename should not move file outside current directory")
	}
	if !strings.Contains(m.statusMsg, "path separators") {
		t.Fatalf("statusMsg = %q, want path separator error", m.statusMsg)
	}
}

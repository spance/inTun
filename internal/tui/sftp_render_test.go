package tui

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
)

func TestRenderSFTPPreviewTruncatesAndCapsLines(t *testing.T) {
	m := newTestModel(nil)
	m.files.drawer.text = "abcdefghijklmnopqrstuvwxyz\nline-2\nline-3"

	rendered := stripANSI(m.filePage().renderSFTPPreview(10, 2))
	if !strings.Contains(rendered, "Preview") {
		t.Fatalf("preview render missing title:\n%s", rendered)
	}
	if strings.Contains(rendered, "line-3") {
		t.Fatalf("preview should cap rendered lines:\n%s", rendered)
	}
	if strings.Contains(rendered, "abcdefghijklmnopqrstuvwxyz") {
		t.Fatalf("preview should truncate long lines:\n%s", rendered)
	}
}

func TestViewSFTPShortcuts(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m.files.panels[local].files = []sftp.FileEntry{{Name: "test.txt", IsDir: false}}
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "remote.txt", IsDir: false}}
	output := m.View().Content
	clean := stripANSI(output)
	for _, s := range []string{"Open", "Sync", "Sync Dir", "Rename", "Preview", "Close"} {
		if !strings.Contains(clean, s) {
			t.Errorf("SFTP view should contain shortcut '%s'", s)
		}
	}
}

func TestViewSFTPNoTabBar(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m.files.panels[local].files = []sftp.FileEntry{{Name: "test.txt", IsDir: false}}
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "remote.txt", IsDir: false}}

	clean := stripANSI(m.View().Content)
	lines := strings.Split(clean, "\n")
	if len(lines) < 3 {
		t.Fatalf("expected SFTP view lines, got %d", len(lines))
	}
	if strings.Contains(lines[1], "LOCAL") || strings.Contains(lines[1], "REMOTE") {
		t.Fatalf("SFTP should not render a standalone tab row: %q", lines[1])
	}
	if !strings.Contains(clean, "LOCAL") || !strings.Contains(clean, "REMOTE") {
		t.Fatal("SFTP panel labels should remain visible")
	}
}

func TestViewSFTPTopBarKeepsSingleModeTag(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m.files.hostLabel = "user@example.com:22"

	firstLine := strings.Split(stripANSI(m.View().Content), "\n")[0]
	if strings.Count(firstLine, "SFTP") != 1 {
		t.Fatalf("SFTP top bar should not duplicate the mode label: %q", firstLine)
	}
	if !strings.Contains(firstLine, "v1.0.0") {
		t.Fatalf("version tag should remain visible: %q", firstLine)
	}
}

func TestRenderSFTPPanelSplitsTitleAndPath(t *testing.T) {
	m := newTestModelWithTunnel()
	m.files.panels[local].dir = "/path/to/intun"
	m.files.panels[local].files = []sftp.FileEntry{{Name: "file.txt", Size: 1024}}

	clean := stripANSI(m.filePage().renderPanel(local, 48, 12))
	lines := strings.Split(clean, "\n")

	labelLine := -1
	pathLine := -1
	for i, line := range lines {
		if strings.Contains(line, "LOCAL") && strings.Contains(line, "1 items") {
			labelLine = i
		}
		if strings.Contains(line, "path") && strings.Contains(line, "intun") {
			pathLine = i
		}
	}
	if labelLine < 0 {
		t.Fatalf("panel should render label and item count on the title line:\n%s", clean)
	}
	if pathLine < 0 {
		t.Fatalf("panel should render the current path:\n%s", clean)
	}
	if labelLine == pathLine {
		t.Fatalf("panel path should be on a dedicated line, got:\n%s", clean)
	}
	if !strings.Contains(clean, "1-1/1") {
		t.Fatalf("panel range should count real entries, not parent row:\n%s", clean)
	}
}

func TestRenderSFTPEntryLineUsesSubtleCursorAndParentPath(t *testing.T) {
	clean := stripANSI(renderSFTPEntryLine(nil, 0, 0, 40, true))
	if !strings.Contains(clean, "› ../") {
		t.Fatalf("parent entry should use subtle cursor and ../ label, got %q", clean)
	}
	if strings.Contains(clean, "❯") {
		t.Fatalf("entry line should not use old heavy cursor marker: %q", clean)
	}
	if strings.Contains(clean, "/ ..") {
		t.Fatalf("entry line should not use old directory marker column: %q", clean)
	}
}

func TestRenderSFTPEntryLineShowsColumnsAndFileKinds(t *testing.T) {
	modTime := time.Date(2026, 6, 25, 23, 9, 0, 0, time.UTC)
	files := []sftp.FileEntry{
		{Name: "config", IsDir: true, Mode: os.ModeDir | 0755, ModTime: modTime},
		{Name: "current", Mode: os.ModeSymlink | 0777, ModTime: modTime},
	}

	dirLine := stripANSI(renderSFTPEntryLine(files, 1, 0, 72, true))
	if !strings.Contains(dirLine, "config/") ||
		!strings.Contains(dirLine, "drwxr-xr-x") ||
		!strings.Contains(dirLine, "DIR") ||
		!strings.Contains(dirLine, "06-25 23:09") {
		t.Fatalf("directory line should show name, type and modified column: %q", dirLine)
	}
	linkLine := stripANSI(renderSFTPEntryLine(files, 2, 0, 72, true))
	if !strings.Contains(linkLine, "current") || !strings.Contains(linkLine, "Lrwxrwxrwx") || !strings.Contains(linkLine, "LINK") {
		t.Fatalf("symlink line should show link type token: %q", linkLine)
	}
}

func TestRenderSFTPPanelShowsInternalScrollMarker(t *testing.T) {
	m := newTestModelWithTunnel()
	files := make([]sftp.FileEntry, 20)
	for i := range files {
		files[i] = sftp.FileEntry{Name: fmt.Sprintf("file-%02d.txt", i), Size: int64(i + 1), Mode: 0644}
	}
	m.files.panels[local].cursor.offset = 6
	m.files.panels[local].cursor.index = 7

	m.files.panels[local].files = files
	m.files.panels[local].dir = "/tmp"
	clean := stripANSI(m.filePage().renderPanel(local, 52, 10))
	if !strings.Contains(clean, "┃") {
		t.Fatalf("long SFTP panel should render an internal scroll marker:\n%s", clean)
	}
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > 52 {
			t.Fatalf("panel line width = %d, want <= 52: %q", got, line)
		}
	}
}

func TestRenderSFTPSelectedDetailShowsFocusedEntry(t *testing.T) {
	m := newTestModelWithTunnel()
	m.files.focus = 1
	m.files.panels[remote].dir = "/home/example"
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "remote.txt", Size: 2048, Mode: 0644}}
	m.files.panels[remote].cursor.index = 1

	clean := stripANSI(m.filePage().renderSFTPSelectedDetail(90))
	for _, want := range []string{"REMOTE", "selected", "remote.txt", "file", "-rw-r--r--", "2.00 KB"} {
		if !strings.Contains(clean, want) {
			t.Fatalf("selected detail missing %q: %q", want, clean)
		}
	}
}

func TestViewSFTPStatusUsesModalMask(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m.files.panels[local].files = []sftp.FileEntry{{Name: "panel-local.bin", IsDir: false}}
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "panel-remote.bin", IsDir: false}}
	m.statusMsg = "SFTP upload complete\nFROM: /local/test.txt\nTO: /remote/test.txt"
	m.statusConfirm = true

	clean := stripANSI(m.View().Content)
	if !strings.Contains(clean, "Notice") || !strings.Contains(clean, "SFTP upload complete") {
		t.Fatalf("expected SFTP status modal, got:\n%s", clean)
	}
	if !strings.Contains(clean, "OK") {
		t.Fatalf("confirmed SFTP status modal should show OK action:\n%s", clean)
	}
	if strings.Contains(clean, "panel-local.bin") || strings.Contains(clean, "panel-remote.bin") {
		t.Fatalf("SFTP modal mask should hide panel content:\n%s", clean)
	}
}

func TestViewSFTPRenameInput(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m.files.panels[local].files = []sftp.FileEntry{{Name: "old.txt", IsDir: false}}
	m.files.panels[remote].files = []sftp.FileEntry{}
	m.files.drawer.kind = renameDrawer
	m.files.drawer.text = "new.txt"
	output := m.View().Content
	clean := stripANSI(output)
	if !strings.Contains(clean, "Rename: new.txt_") {
		t.Error("Should show rename input")
	}
	if !strings.Contains(clean, "Confirm") {
		t.Error("Should show confirm hint")
	}
}

func TestRenderSFTPEntryLineFitsWidthWithLargeSize(t *testing.T) {
	width := 24
	line := renderSFTPEntryLine(
		[]sftp.FileEntry{{Name: "very-long-file-name-that-needs-truncation.bin", Size: 123456789}},
		1,
		1,
		width,
		true,
	)
	clean := stripANSI(line)

	if got, wantMax := lipgloss.Width(clean), width-4; got > wantMax {
		t.Fatalf("entry line width = %d, want <= %d: %q", got, wantMax, clean)
	}
	if !strings.Contains(clean, "MB") {
		t.Fatalf("entry line should keep size visible, got %q", clean)
	}
}

func TestRenderSFTPProgressClampsPercent(t *testing.T) {
	m := newTestModelWithTunnel()
	m.files.transfer.direction = "↑"
	m.files.transfer.progress = sftp.NewProgressInfo("file.txt", 10)
	m.files.transfer.progress.Update(20, 10, "file.txt")

	clean := stripANSI(m.filePage().renderSFTPProgress(20))
	if !strings.Contains(clean, "100%") {
		t.Fatalf("progress should clamp over-complete transfer to 100%%, got %q", clean)
	}
}

func TestRenderSFTPProgressFitsNarrowWidthWithLongSpeed(t *testing.T) {
	m := newTestModelWithTunnel()
	m.files.transfer.direction = "↓"
	m.files.transfer.progress = sftp.NewProgressInfo("very-long-file-name-that-needs-middle-truncation.tar.gz", 100)
	m.files.transfer.progress.Update(50, 100, "very-long-file-name-that-needs-middle-truncation.tar.gz")
	m.files.transfer.progress.SetSpeed(123456789)

	const width = 20
	clean := stripANSI(m.filePage().renderSFTPProgress(width))
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > width {
			t.Fatalf("progress line width = %d, want <= %d: %q", got, width, line)
		}
	}
}

func TestViewSFTPLayoutFitsNarrowWidth(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = ScreenSFTP
	m.width = 80
	m.height = 20
	m.files.panels[local].dir = "/path/to/a-very-long-local-directory-name"
	m.files.panels[remote].dir = "/home/example/a-very-long-remote-directory-name"
	m.files.panels[local].files = []sftp.FileEntry{{Name: "very-long-local-file-name-that-needs-truncation.bin", Size: 987654321}}
	m.files.panels[remote].files = []sftp.FileEntry{{Name: "very-long-remote-file-name-that-needs-truncation.bin", Size: 123456789}}

	clean := stripANSI(m.View().Content)
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > 80 {
			t.Fatalf("SFTP view line width = %d, want <= 80: %q", got, line)
		}
	}
}

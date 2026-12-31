package browser

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/sftp"
)

func TestRenderSFTPPreviewTruncatesAndCapsLines(t *testing.T) {
	m := Frame{Model: &Model{}}
	m.Drawer.Text = "abcdefghijklmnopqrstuvwxyz\nline-2\nline-3"

	rendered := ansi.Strip(m.renderSFTPPreview(10, 2))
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

func TestRenderSFTPPanelSplitsTitleAndPath(t *testing.T) {
	m := Frame{Model: &Model{}}
	m.Panels[Local].Dir = "/path/to/intun"
	m.Panels[Local].Entries = []sftp.FileEntry{{Name: "file.txt", Size: 1024}}

	clean := ansi.Strip(m.renderPanel(Local, 48, 12))
	lines := strings.Split(clean, "\n")

	labelLine := -1
	pathLine := -1
	for i, line := range lines {
		if strings.Contains(line, "LOCAL") && strings.Contains(line, "1 item") {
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
	if strings.Contains(clean, "1-1") || strings.Contains(clean, "1 items") {
		t.Fatalf("short panels should show a single count:\n%s", clean)
	}
}

func TestRenderSFTPEntryLineUsesSubtleCursorAndParentPath(t *testing.T) {
	clean := ansi.Strip(renderSFTPEntryLine(nil, 0, 0, 40, true))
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

func TestEntryNameKeepsExtension(t *testing.T) {
	entry := sftpEntryView{name: "部署-preview.longext"}
	for _, width := range []int{13, 14, 16} {
		got := entry.displayName(width)
		if lipgloss.Width(got) > width || !strings.HasPrefix(got, "部") || !strings.HasSuffix(got, ".longext") {
			t.Fatalf("filename %q at width %d", got, width)
		}
	}
}

func TestRenderSFTPEntryLineShowsColumnsAndFileKinds(t *testing.T) {
	modTime := time.Date(2026, 6, 25, 23, 9, 0, 0, time.UTC)
	files := []sftp.FileEntry{
		{Name: "config", IsDir: true, Mode: os.ModeDir | 0755, ModTime: modTime},
		{Name: "current", Mode: os.ModeSymlink | 0777, ModTime: modTime},
	}

	dirLine := ansi.Strip(renderSFTPEntryLine(files, 1, 0, 72, true))
	if !strings.Contains(dirLine, "config/") ||
		!strings.Contains(dirLine, "drwxr-xr-x") ||
		!strings.Contains(dirLine, "DIR") ||
		!strings.Contains(dirLine, "06-25 23:09") {
		t.Fatalf("directory line should show name, type and modified column: %q", dirLine)
	}
	linkLine := ansi.Strip(renderSFTPEntryLine(files, 2, 0, 72, true))
	if !strings.Contains(linkLine, "current") || !strings.Contains(linkLine, "Lrwxrwxrwx") || !strings.Contains(linkLine, "LINK") {
		t.Fatalf("symlink line should show link type token: %q", linkLine)
	}
}

func TestRenderSFTPPanelShowsInternalScrollMarker(t *testing.T) {
	m := Frame{Model: &Model{}}
	files := make([]sftp.FileEntry, 20)
	for i := range files {
		files[i] = sftp.FileEntry{Name: fmt.Sprintf("file-%02d.txt", i), Size: int64(i + 1), Mode: 0644}
	}
	m.Panels[Local].Cursor.Offset = 6
	m.Panels[Local].Cursor.Index = 7

	m.Panels[Local].Entries = files
	m.Panels[Local].Dir = "/tmp"
	clean := ansi.Strip(m.renderPanel(Local, 52, 10))
	if !strings.Contains(clean, "┃") || !strings.Contains(clean, "6-10 / 20 items") {
		t.Fatalf("long SFTP panel should render an internal scroll marker:\n%s", clean)
	}
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > 52 {
			t.Fatalf("panel line width = %d, want <= 52: %q", got, line)
		}
	}
}

func TestSpecialFilesHaveDistinctMetadata(t *testing.T) {
	for mode, want := range map[os.FileMode]string{
		os.ModeSocket: "SOCK", os.ModeDevice: "DEV", os.ModeNamedPipe: "PIPE", os.ModeIrregular: "IRREG", os.ModeSymlink: "LINK",
	} {
		entry := sftp.FileEntry{Name: "entry", Mode: mode | 0600, Size: 1 << 20}
		row := ansi.Strip(renderSFTPEntryLine([]sftp.FileEntry{entry}, 1, 0, 80, true))
		if !strings.Contains(row, want) || strings.Contains(row, "MB") {
			t.Errorf("misleading metadata for %s: %s", mode, row)
		}
	}
}

func TestBreadcrumbPreservesLeafAcrossPlatforms(t *testing.T) {
	for _, tc := range []struct {
		path  string
		width int
		want  string
	}{
		{"/", 1, "/"}, {"", 8, "-"}, {"ignored", 0, ""},
		{"/archive/very-long/path/build", 20, "/ ... / path / build"},
		{`C:\archive\very-long\path\build`, 18, "... / path / build"},
	} {
		got := formatSFTPBreadcrumb(tc.path, tc.width)
		if got != tc.want || lipgloss.Width(got) > tc.width {
			t.Errorf("breadcrumb = %q, want %q within %d", got, tc.want, tc.width)
		}
	}
	for width := 1; width < 18; width++ {
		for _, path := range []string{"/directory/file", "/deep/nested/directory/file"} {
			got := formatSFTPBreadcrumb(path, width)
			if lipgloss.Width(got) > width || (width >= 11 && !strings.HasSuffix(got, "file")) {
				t.Errorf("breadcrumb %q at %d", got, width)
			}
		}
	}
}

func TestRenderSFTPSelectedDetailShowsFocusedEntry(t *testing.T) {
	m := Frame{Model: &Model{}}
	m.Focus = 1
	m.Panels[Remote].Dir = "/home/example"
	m.Panels[Remote].Entries = []sftp.FileEntry{{Name: "remote.txt", Size: 2048, Mode: 0644}}
	m.Panels[Remote].Cursor.Index = 1

	clean := ansi.Strip(m.renderSFTPSelectedDetail(90))
	for _, want := range []string{"REMOTE", "selected", "remote.txt", "file", "-rw-r--r--", "2.00 KB"} {
		if !strings.Contains(clean, want) {
			t.Fatalf("selected detail missing %q: %q", want, clean)
		}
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
	clean := ansi.Strip(line)

	if got, wantMax := lipgloss.Width(clean), width-4; got > wantMax {
		t.Fatalf("entry line width = %d, want <= %d: %q", got, wantMax, clean)
	}
	if !strings.Contains(clean, "MB") {
		t.Fatalf("entry line should keep size visible, got %q", clean)
	}
}

func TestRenderSFTPProgressClampsPercent(t *testing.T) {
	m := Frame{Model: &Model{}}
	m.Direction = "↑"
	m.Progress = sftp.NewProgressInfo("file.txt", 10)
	m.Progress.Update(20, 10, "file.txt")

	clean := ansi.Strip(m.renderSFTPProgress(20))
	if !strings.Contains(clean, "100%") {
		t.Fatalf("progress should clamp over-complete transfer to 100%%, got %q", clean)
	}
}

func TestRenderSFTPProgressFitsNarrowWidthWithLongSpeed(t *testing.T) {
	m := Frame{Model: &Model{}}
	m.Direction = "↓"
	m.Progress = sftp.NewProgressInfo("very-long-file-name-that-needs-middle-truncation.tar.gz", 100)
	m.Progress.Update(50, 100, "very-long-file-name-that-needs-middle-truncation.tar.gz")
	m.Progress.SetSpeed(123456789)

	const width = 20
	clean := ansi.Strip(m.renderSFTPProgress(width))
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > width {
			t.Fatalf("progress line width = %d, want <= %d: %q", got, width, line)
		}
	}
}

func TestPreviewHeight(t *testing.T) {
	m := Frame{}
	m.Height = 8
	if got := m.previewHeight(); got != 4 {
		t.Fatalf("small preview height = %d, want 4", got)
	}
	m.Height = 80
	if got := m.previewHeight(); got != 8 {
		t.Fatalf("large preview height = %d, want 8", got)
	}
}

func TestSFTPPanelHeightMatchesVisibleRows(t *testing.T) {
	m := Frame{Model: &Model{}}

	m.Height = 24

	for _, transferring := range []bool{false, true} {
		m.Transferring = transferring
		p := m
		rows := p.Layout().ListRows
		view := p.renderPanel(Local, 52, rows+sftpPanelRowsAroundList)
		if got := strings.Count(view, "\n") + 1 - sftpPanelRowsAroundList; got != rows {
			t.Fatalf("panel list rows = %d, want %d (transfer=%v)", got, rows, transferring)
		}
	}
}

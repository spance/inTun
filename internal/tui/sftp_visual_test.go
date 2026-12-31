package tui

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
)

func TestSFTPStylesAcrossPanelBreakpoints(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m.screen = components.ScreenSFTP
	m.files.Focus = browser.Remote
	panel := m.files.ActivePanel()
	panel.Dir = "/data/releases"
	panel.Entries = append([]sftp.FileEntry{
		{Name: "archive.txt", Mode: 0644}, {Name: "run.sh", Mode: 0755},
		{Name: "current", Mode: os.ModeSymlink | 0777},
	}, make([]sftp.FileEntry, 64)...)
	panel.Cursor.Index = 1
	for _, width := range []int{80, 89, 90, 121, 160, 240} {
		m.resize(width, 24)
		view := m.View().Content
		crumb := styledLine(t, view, "releases")
		assertCellColors(t, crumb, "data", theme.ColorMuted, nil)
		assertCellColors(t, crumb, "releases", theme.ColorSelected, nil)
		exec := styledLine(t, view, "run.sh")
		assertCellColors(t, exec, "run.sh", theme.ColorSuccess, nil)
		assertCellColors(t, styledLine(t, view, "current"), "current", theme.ColorRemote, nil)
		row := styledLine(t, view, "› archive.txt")
		assertCellColors(t, row, "archive", theme.ColorSelected, theme.ColorPanelHi)
		assertCellColors(t, row, "┃", theme.ColorRemote, nil)
		detail := styledLine(t, view, "selected")
		assertRowBackground(t, detail, width, theme.ColorSurface)
		assertCellColors(t, detail, "REMOTE", theme.ColorRemote, theme.ColorSurface)
	}
}

func TestTransferReportRetainsOutcomeAndActionOnResize(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m.screen = components.ScreenSFTP
	m.notice = transferNotice(sftpTransferResult{
		request: sftp.SyncRequest{Direction: sftp.SyncDownload, Source: "/data/file", Target: "/work/file"},
		report: sftp.TransferReport{FilesCopied: 8, SkippedCount: 1,
			Skipped: []sftp.SkippedItem{{Path: strings.Repeat("long/", 12), Reason: "permission denied"}}},
	})
	for _, size := range [][2]int{{32, 8}, {40, 10}, {80, 24}, {160, 44}} {
		m.resize(size[0], size[1])
		body := checkedPage(t, m)
		for _, want := range []string{"SFTP download with skips", "REMOTE -> LOCAL", "OK"} {
			if !strings.Contains(body, want) {
				t.Fatalf("missing %q at %v:\n%s", want, size, body)
			}
		}
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
		if body := checkedPage(t, m); !strings.Contains(body, "TO: /work/file") || !strings.Contains(body, "OK") {
			t.Fatal(body)
		}
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
	}
	m = updateModel(m, keyEnter())
	if m.notice.RequireAck {
		t.Fatal("acknowledgement did not close transfer report")
	}
}

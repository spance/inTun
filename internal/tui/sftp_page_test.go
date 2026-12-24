package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/sftp"
)

func TestLeavingMainCancelsOpeningAndClosesLateClient(t *testing.T) {
	m := newTestModel([]config.Host{{Name: "test"}})
	defer m.Close()
	id, ctx := m.filePage().begin("Opening SFTP")
	m.setStatusMsg("Opening SFTP...")
	m = updateModel(m, keyMsg("c"))
	if ctx.Err() != context.Canceled || m.screen != ScreenSelectHost || m.statusMsg != "" {
		t.Fatal("leaving main kept the old opening operation")
	}
	old := newSyncClient(t)
	updated, cmd := m.Update(sftpOpenResultMsg{operationID: id, Workspace: sftp.Workspace{Client: old}})
	m = updated.(Model)
	if cmd == nil || m.screen != ScreenSelectHost || m.files.client != nil {
		t.Fatal("late client took over the active page")
	}
	cmd()
	if _, err := old.ReadRemoteDir(t.Context(), "remote"); err == nil {
		t.Fatal("late client was not closed")
	}
}

func TestLoadingSpinnerStopsWhenDrawerIsHidden(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	if cmd := m.filePage().tick(m.filePageVisible()); cmd != nil {
		t.Fatal("idle spinner scheduled")
	}
	m.screen = ScreenSFTP
	m.files.operation.active = true
	start := m.filePage().tick(m.filePageVisible())
	if start == nil || m.filePage().tick(m.filePageVisible()) != nil {
		t.Fatal("spinner was not scheduled exactly once")
	}
	updated, next := m.Update(start())
	if next == nil {
		t.Fatal("loading spinner did not animate")
	}
	m = updated.(Model)
	m.files.operation.active = false
	updated, next = m.Update(m.files.spinner.Tick())
	if next != nil || updated.(Model).files.spinning {
		t.Fatal("hidden spinner kept scheduling frames")
	}
}

func TestFileJobRejectsStaleAndRepeatedResults(t *testing.T) {
	var job fileJob
	first, old := job.start(t.Context())
	second, current := job.start(t.Context())
	if old.Err() != context.Canceled || job.finish(first) || current.Err() != nil {
		t.Fatal("stale result affected current job")
	}
	if !job.finish(second) || current.Err() != context.Canceled || job.finish(second) {
		t.Fatal("result must be consumed exactly once")
	}
}

func TestFilePageRefreshWaitsForNavigation(t *testing.T) {
	for _, fail := range []bool{false, true} {
		m := syncTestModel(t)
		page := m.filePage()
		next := filepath.Join(page.panels[local].dir, "sub")
		if !fail {
			if err := os.Mkdir(next, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(next, "inside"), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		id, _ := page.transfer.start(t.Context())
		navigate := page.navigate(local, next)
		op := page.operation.id
		completed := sftpTransferResult{id: id, request: sftp.SyncRequest{Direction: sftp.SyncUpload}}
		if cmd := page.update(completed); cmd != nil || !page.needsRefresh || page.operation.id != op {
			t.Fatal("automatic refresh interrupted navigation")
		}
		refresh := page.update(navigate())
		if refresh == nil || page.needsRefresh {
			t.Fatal("expected a single deferred refresh")
		}
		page.update(refresh())
		if !m.statusConfirm || !strings.Contains(m.statusMsg, "upload complete") {
			t.Fatalf("lost transfer notice: %q", m.statusMsg)
		}
		if fail {
			if !strings.Contains(m.statusMsg, "Cannot open directory") {
				t.Fatalf("lost navigation failure: %q", m.statusMsg)
			}
		} else if panel := page.panels[local]; panel.dir != next || len(panel.files) != 1 || panel.files[0].Name != "inside" {
			t.Fatalf("refreshed stale directory: %+v", panel)
		}
		completed.err = errors.New("duplicate")
		if cmd := page.update(completed); cmd != nil || strings.Contains(m.statusMsg, "duplicate") {
			t.Fatal("replayed completion")
		}
		if err := m.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFilePageRejectsInvalidChildBeforeAnyOperation(t *testing.T) {
	m := syncTestModel(t)
	defer m.Close()
	panel := &m.files.panels[remote]
	panel.files = []sftp.FileEntry{{Name: "../escape"}}
	m.files.focus = remote
	for _, key := range []string{"s", "v", "n"} {
		updated, cmd := m.Update(keyMsg(key))
		page := updated.(Model)
		if cmd != nil || page.files.operation.active || page.files.drawer.kind != 0 || page.statusMsg != "Invalid file name" {
			t.Errorf("unsafe name accepted by %q", key)
		}
	}
}

func TestSFTPViewReservesFooterForDrawers(t *testing.T) {
	for _, size := range [][2]int{{32, 8}, {32, 12}, {48, 16}, {80, 18}, {120, 22}} {
		for _, mode := range []string{"files", "preview", "rename", "transfer", "loading", "both"} {
			m := newTestModel(nil)
			m.screen = ScreenSFTP
			m.resize(size[0], size[1])
			m.files.panels[local].files = make([]sftp.FileEntry, 100)
			switch mode {
			case "preview":
				m.files.drawer = fileDrawer{kind: previewDrawer, text: strings.Repeat("text\n", 20)}
			case "rename":
				m.files.drawer = fileDrawer{kind: renameDrawer, text: strings.Repeat("name", 32)}
			case "transfer", "both":
				m.files.operation.active = mode == "both"
				m.files.transfer.active = true
				m.files.transfer.progress = sftp.NewProgressInfo("file", 1)
			case "loading":
				m.files.operation.active = true
				m.files.loadingLabel = "Opening directory"
			}
			content := m.View().Content
			lines := strings.Split(stripANSI(content), "\n")
			if lipgloss.Width(content) > m.width || len(lines) != m.height || strings.TrimSpace(lines[len(lines)-1]) == "" {
				t.Errorf("%s %dx%d got %dx%d:\n%s", mode, m.width, m.height, lipgloss.Width(content), len(lines), stripANSI(content))
			}
			_ = m.Close()
		}
	}
}

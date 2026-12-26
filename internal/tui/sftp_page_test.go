package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/sftp"
)

func TestSFTPContextAndPreviewHeightFallbacks(t *testing.T) {
	m := Model{}
	if m.filePage().ctx == nil {
		t.Fatal("sftpContext should return a background context when cancelCtx is nil")
	}
	m.height = 8
	if got := m.filePage().previewHeight(); got != 4 {
		t.Fatalf("small preview height = %d, want 4", got)
	}
	m.height = 80
	if got := m.filePage().previewHeight(); got != 8 {
		t.Fatalf("large preview height = %d, want 8", got)
	}
}

func TestSFTPScrollStateTracksCursor(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.height = 18
	for i := 0; i < 30; i++ {
		m.files.panels[local].files = append(m.files.panels[local].files, sftp.FileEntry{Name: fmt.Sprintf("file-%02d.txt", i)})
	}

	for i := 0; i < 15; i++ {
		m = updateModel(m, keyDown())
	}

	visible := m.filePage().layout().listRows
	if m.files.panels[local].cursor.offset == 0 {
		t.Fatal("scroll should advance when cursor moves below the visible list")
	}
	if m.files.panels[local].cursor.index < m.files.panels[local].cursor.offset || m.files.panels[local].cursor.index >= m.files.panels[local].cursor.offset+visible {
		t.Fatalf("cursor %d should be visible in scroll window [%d,%d)", m.files.panels[local].cursor.index, m.files.panels[local].cursor.offset, m.files.panels[local].cursor.offset+visible)
	}
}

func TestSFTPPanelHeightMatchesVisibleRows(t *testing.T) {
	m := newTestModel(nil)
	m.screen = ScreenSFTP
	m.height = 24

	for _, transferring := range []bool{false, true} {
		m.files.transfer.active = transferring
		p := m.filePage()
		rows := p.layout().listRows
		view := p.renderPanel(local, 52, rows+sftpPanelRowsAroundList)
		if got := strings.Count(view, "\n") + 1 - sftpPanelRowsAroundList; got != rows {
			t.Fatalf("panel list rows = %d, want %d (transfer=%v)", got, rows, transferring)
		}
	}
}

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

func TestSFTPOpenDismissRetryAndFailure(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	updated, open := m.Update(keyMsg("f"))
	m = updated.(Model)
	if open == nil || !m.files.operation.active || m.screen != ScreenMain {
		t.Fatal("should remain on the list while SFTP is opening")
	}
	id := m.files.operation.id
	updated, duplicate := m.Update(keyMsg("f"))
	m = updated.(Model)
	if duplicate != nil || !m.files.operation.active || m.files.operation.id != id {
		t.Fatal("repeated f replaced the pending request")
	}
	m = updateModel(m, keyEsc())
	late := open().(sftpOpenResultMsg)
	if !errors.Is(late.err, context.Canceled) {
		t.Fatalf("cancelled command tried to open the client: %v", late.err)
	}
	updated, retry := m.Update(keyMsg("f"))
	m = updateModel(updated.(Model), late)
	if m.err != nil || !m.files.operation.active || m.files.operation.id == id {
		t.Fatal("late failure affected retry")
	}
	// The ordinary mock connection intentionally lacks an SFTP provider.
	m = runCommandChain(t, m, retry)
	if m.files.operation.active || m.screen != ScreenMain || m.err == nil || !strings.Contains(m.err.Error(), "does not support SFTP") {
		t.Fatalf("failed to surface the current request error: %v", m.err)
	}
}

func TestSFTPOpenWorkspaceAndReturnToParent(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	current, ok := m.list.frame().current()
	if !ok {
		t.Fatal("missing tunnel")
	}
	fs := newSyncRemote(t)
	if err := fs.Mkdir("remote/sub", 0700); err != nil {
		t.Fatal(err)
	}
	open := m.filePage().open(current, func(id int) (sftp.RemoteFS, error) {
		if id != current.ID {
			t.Fatal("opened a different tunnel")
		}
		return fs, nil
	})
	m = runCommandChain(t, m, open)
	if m.screen != ScreenSFTP || m.files.client == nil || m.files.hostLabel != "user@example.com:22" || m.files.focus != local {
		t.Fatalf("failed to open workspace: %v", m.err)
	}
	localDir := m.files.panels[local].dir
	m = updateModel(m, keyTab())
	m = updateModel(m, keyDown())
	for wantCursor, want := range []string{"remote/sub", "remote"} {
		updated, cmd := m.Update(keyEnter())
		m = runCommandChain(t, updated.(Model), cmd)
		if m.files.panels[remote].dir != want || m.files.panels[local].dir != localDir || m.files.panels[remote].cursor.index != wantCursor {
			t.Fatalf("navigation to %q changed the wrong panel or cursor", want)
		}
	}
	if selected, ok := m.files.panels[remote].selected(); !ok || selected.Name != "sub" {
		t.Fatal("returning to the parent should select the directory just left")
	}
	m = updateModel(m, keyTab())
	m.files.panels[local].dir = filepath.Join(localDir, "child")
	updated, cmd := m.Update(keyEnter())
	m = runCommandChain(t, updated.(Model), cmd)
	if m.files.panels[local].dir != localDir {
		t.Fatal("local parent navigation did not use the platform path")
	}
	updated, cmd = m.Update(keyEsc())
	m = runCommandChain(t, updated.(Model), cmd)
	if m.screen != ScreenMain || m.files.client != nil || m.files.panels[local].files != nil {
		t.Fatal("exiting did not release the workspace")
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

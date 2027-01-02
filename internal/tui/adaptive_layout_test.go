package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/tunnels"
	"github.com/spance/intun/internal/tunnel"
)

func checkedPage(t *testing.T, m Model) string {
	t.Helper()
	view := m.View().Content
	if lipgloss.Width(view) > m.width || lipgloss.Height(view) != m.height {
		t.Fatalf("%s: got %dx%d, terminal %dx%d:\n%s", m.screenName(), lipgloss.Width(view), lipgloss.Height(view), m.width, m.height, stripANSI(view))
	}
	return stripANSI(view)
}

func TestAdaptiveTunnelEndpointsAndMetrics(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	item := tunnel.Snapshot{
		ID: 27, Name: strings.Repeat("edge-\u8282\u70b9.", 20) + "example.com",
		Status: tunnel.StatusRunning, LatencyKnown: true, Latency: 25 * time.Millisecond,
		UploadSpeed: 35000, DownloadSpeed: 74000, UploadBytes: 2 << 20, DownloadBytes: 6 << 20,
		Forward: session.ForwardSpec{
			Type: session.Remote, Protocol: session.UDP,
			LocalAddr: "[2001:db8:123:456::1]:65432", RemoteAddr: strings.Repeat("gateway.", 18) + "example.com:54321",
		},
	}
	list := &listControlsStub{items: []tunnel.Snapshot{item}}
	m.list = tunnels.New(list)
	for _, width := range []int{32, 36, 40, 47, 48, 52, 55, 56, 64, 66, 80, 87, 88, 90, 101, 102, 103, 110, 164} {
		m.resize(width, 13)
		content := checkedPage(t, m)
		for _, want := range []string{"#27 edge-", "UDP REMOTE", "LOCAL", ":65432", ":54321", "TX", "RX", "Running", "Quit"} {
			if !strings.Contains(content, want) {
				t.Fatalf("missing %q at %d:\n%s", want, width, content)
			}
		}
		wantRTT := -1
		if width >= 102 {
			wantRTT = lineIndex(content, "UDP REMOTE")
		} else if width >= 48 {
			wantRTT = lineIndex(content, "Running")
		}
		if lineIndex(content, "RTT 25ms") != wantRTT || strings.Count(content, "RTT") > 1 {
			t.Fatalf("misplaced RTT at %d:\n%s", width, content)
		}
		if width >= 88 {
			rows := strings.Split(content, "\n")
			for _, pair := range [][2]string{{"↑", "TX"}, {"↓", "RX"}} {
				i := lineIndex(content, pair[0])
				if i < 0 {
					t.Fatalf("missing %q in %s", pair[0], content)
				}
				speed := rows[i]
				total := rows[lineIndex(content, "UDP REMOTE")]
				speedCol := lipgloss.Width(strings.SplitN(speed, pair[0], 2)[0])
				totalCol := lipgloss.Width(strings.SplitN(total, pair[1], 2)[0])
				if speedCol != totalCol {
					t.Fatalf("column mismatch: %d/%d\n%s", speedCol, totalCol, content)
				}
			}
		}
	}
	list.items[0].UploadSpeed = 1 << 60
	list.items[0].DownloadBytes = 1 << 60
	for _, width := range []int{32, 64, 88, 120} {
		m.resize(width, 12)
		page := checkedPage(t, m)
		if !strings.Contains(page, "RX") || !strings.Contains(page, "MB/s") {
			t.Fatalf("large metric hidden:\n%s", page)
		}
	}
}

func TestTunnelHeaderSpacingAndPagination(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	items := make([]tunnel.Snapshot, 50)
	for i := range items {
		items[i] = tunnel.Snapshot{ID: i + 1, Name: "edge", Status: tunnel.StatusRunning}
	}
	m.list = tunnels.New(&listControlsStub{items: items})
	for _, height := range []int{8, 15, 16, 30} {
		m.resize(120, height)
		summary := 1
		if height >= 16 {
			summary++
		}
		for _, compact := range []bool{false, true} {
			page := checkedPage(t, m)
			if lineIndex(page, "ALL 50") != summary || lineIndex(page, "Quit") != height-1 {
				t.Fatalf("incorrect header or footer placement at %d rows:\n%s", height, page)
			}
			if compact {
				visible := strings.Count(page, "edge")
				m = updateModel(m, keyPgDown())
				if m.list.Index() != visible {
					t.Fatalf("page jump = %d, visible = %d", m.list.Index(), visible)
				}
				m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
			}
			m = updateModel(m, keyTab())
		}
	}
}

func TestFileGridAnchorsMissingMetadata(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m.screen = components.ScreenSFTP
	m.resize(161, 12)
	m.files.Panels[browser.Local] = browser.Panel{Dir: "/tmp/source", Entries: []sftp.FileEntry{
		{Name: "report.csv", Mode: 0600, Size: 2048, ModTime: time.Date(2026, 5, 2, 10, 12, 0, 0, time.UTC)},
		{Name: "notes.md", Size: 2048},
	}, Cursor: components.Selection{Index: 1}}
	m.files.Panels[browser.Remote].Dir = "/var/downloads"
	page := checkedPage(t, m)
	lines := strings.Split(page, "\n")
	col := func(name string) int {
		index := lineIndex(page, name)
		if index < 0 || !strings.Contains(lines[index], "2.00 KB") {
			t.Fatalf("missing row %s", name)
		}
		return lipgloss.Width(strings.SplitN(lines[index], "2.00 KB", 2)[0])
	}
	if col("notes.md") != col("report.csv") || !strings.Contains(page, "Modified") || !strings.Contains(page, "UPLOAD -> REMOTE") {
		t.Fatal("misaligned data or missing transfer direction")
	}
}

func TestCompactTableKeepsSelectionAndUsesVisiblePageSize(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	controls := &listControlsStub{items: make([]tunnel.Snapshot, 1000)}
	for i := range controls.items {
		controls.items[i] = tunnel.Snapshot{
			Name: "office", ID: i + 1, Status: tunnel.StatusRunning,
			Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "127.0.0.1:8181", RemoteAddr: "127.0.0.1:80"},
		}
	}
	m.list = tunnels.New(controls)
	for _, width := range []int{32, 45, 53, 54, 60, 83, 84, 98, 130, 164} {
		m.resize(width, 14)
		m = updateModel(m, keyTab())
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyDown, IsRepeat: true}))
		if m.list.Index() != 1 {
			t.Fatal("held arrow key did not navigate")
		}
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
		m = updateModel(m, keyPgDown())
		rowHeight := 1
		if width < 84 {
			rowHeight = 2
		}
		if width < 54 {
			rowHeight = 3
		}
		if m.list.Index() != 10/rowHeight {
			t.Fatal("wrong page size")
		}
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
		content := checkedPage(t, m)
		if !strings.Contains(content, "› #1000") || strings.Contains(content, "#1 ") {
			t.Fatalf("wrong visible slice at %d:\n%s", width, content)
		}
		m = updateModel(m, keyMsg("s"))
		if controls.action != "stop" || controls.id != 1000 {
			t.Fatal("table acted on the wrong tunnel")
		}
		m = updateModel(m, keyTab())
		if !strings.Contains(checkedPage(t, m), "#1000") {
			t.Fatal("layout switch moved the selection")
		}
	}
}

func TestShortDialogsAndHelpKeepActionsVisible(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	m.version = "v1.2.0-52-g8d7901b-dirty"
	m.resize(32, 8)
	m = updateModel(m, keyMsg("?"))
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
	if body := checkedPage(t, m); !strings.Contains(body, m.version) || !strings.Contains(body, "Esc") || !strings.Contains(body, "First / last") {
		t.Fatal(body)
	}
	m = updateModel(m, keyEsc())
	m.setStatusConfirm("Download complete\n"+strings.Repeat("line\n", 12), components.ModalField{Label: "DESTINATION", Value: "/target/end.txt"})
	if body := checkedPage(t, m); !strings.Contains(body, "OK") || !strings.Contains(body, "Notice") {
		t.Fatal(body)
	}
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
	if body := checkedPage(t, m); !strings.Contains(body, "end.txt") || !strings.Contains(body, "OK") {
		t.Fatal(body)
	}
	m = updateModel(m, keyEsc())
	if m.modalOffset != 0 {
		t.Fatal("scroll position leaked across dialogs")
	}
}

func TestWrappedHelpVersionLeavesShortcutsReachable(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	m.version = "v2.0.0-rc.1-123-g0123456789ab-dirty"
	m.resize(32, 8)
	m = updateModel(m, keyMsg("?"))
	for _, height := range []int{8, 12} {
		m.resize(32, height)
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
		body := checkedPage(t, m)
		if !strings.Contains(body, m.version[:28]) || !strings.Contains(body, m.version[28:]) ||
			!strings.Contains(body, "Create") || !strings.Contains(body, "Close") {
			t.Fatalf("version or shortcuts clipped at 32x%d:\n%s", height, body)
		}
		m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
		if body = checkedPage(t, m); !strings.Contains(body, "First / last") || !strings.Contains(body, "Close") {
			t.Fatalf("last shortcut unreachable at 32x%d:\n%s", height, body)
		}
	}
}

func TestHostFingerprintIsNotEllipsized(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m.resize(80, 24)
	fingerprint := "SHA256:" + strings.Repeat("a", 43)
	m.auth.Show(t.Context(), session.AuthRequest{Type: session.AuthRequestHostKey, Host: "example.com:22", Fingerprint: fingerprint, Response: make(chan session.AuthResponse, 1)})
	if body := checkedPage(t, m); !strings.Contains(body, fingerprint) {
		t.Fatal(body)
	}
}

func TestShortTerminalExitNeedsExplicitChoice(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	m.resize(28, 5)
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if !strings.Contains(checkedPage(t, m), "Exit? y/n") {
		t.Fatal("expected a visible compact quit prompt")
	}
	for _, key := range []tea.KeyMsg{keyEnter(), tea.KeyPressMsg{Code: 'y', Text: "y", IsRepeat: true}} {
		if _, cmd := m.Update(key); cmd != nil {
			t.Fatal("unexpected confirmation from Enter or a repeated key")
		}
	}
	if _, cmd := m.Update(keyMsg("y")); cmd == nil {
		t.Fatal("explicit exit was ignored")
	}
	m = updateModel(m, keyMsg("n"))
	if m.confirmQuit {
		t.Fatal("cancel did not close the exit prompt")
	}
}

func TestHiddenDialogRejectsBlindConfirmation(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	response := make(chan session.AuthResponse, 1)
	m.auth.Show(t.Context(), session.AuthRequest{Type: session.AuthRequestHostKey, Host: "example.com:22", Response: response})
	for _, size := range [][2]int{{2, 1}, {28, 8}, {120, 6}} {
		m.resize(size[0], size[1])
		checkedPage(t, m)
		m = updateModel(m, keyEnter())
		if len(response) > 0 || !m.auth.Active() {
			t.Fatal("invisible host key was approved")
		}
	}
	m.resize(90, 24)
	m = updateModel(m, keyEsc())
	if len(response) != 1 || (<-response).Accept {
		t.Fatal("host prompt did not recover after resize")
	}
}

package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
)

func TestKeyOwnershipAcrossHelpAndAuthentication(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	if !m.View().KeyboardEnhancements.ReportEventTypes {
		t.Fatal("the terminal was not asked to distinguish repeats and releases")
	}
	m = updateModel(m, tea.KeyReleaseMsg(tea.Key{Code: 'd', Text: "d"}))
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: 'd', Text: "d", IsRepeat: true}))
	m = updateModel(m, keyMsg("?"))
	m = updateModel(m, keyMsg("d"))
	if !m.showHelp || len(m.manager.List()) != 1 || !strings.Contains(stripANSI(m.View().Content), "Reconnect") {
		t.Fatal("help, release or repeat dispatched a destructive command")
	}
	request := session.AuthRequest{Type: session.AuthRequestPassword, Response: make(chan session.AuthResponse, 1)}
	m = updateModel(m, authRequestMsg{request})
	m = updateModel(m, keyMsg("?"))
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	m = updateModel(m, tea.PasteMsg{Content: "ignored"})
	if !strings.Contains(stripANSI(m.View().Content), "Confirm Exit") || m.auth.input != "?" {
		t.Fatal("paste or drawing bypassed the exit dialog")
	}
	m = updateModel(m, keyEsc())
	m = updateModel(m, keyEnter())
	if len(request.Response) != 1 {
		t.Fatal("authentication did not receive a single response")
	}
	if reply := <-request.Response; reply.Password != "?" || m.inputLayer() != helpLayer {
		t.Fatal("authentication did not return focus to help")
	}
	m = updateModel(m, keyEsc())
	if m.inputLayer() != pageLayer {
		t.Fatal("expected page after closing help")
	}
}

func TestTransientNoticeKeepsPageAndConfirmationBlocksInput(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	m.setStatusMsg("Working")
	page := stripANSI(m.View().Content)
	if !strings.Contains(page, "test-tunnel") || !strings.Contains(page, "Working") {
		t.Fatal("a nonblocking notice masked its interactive page")
	}
	m.setStatusConfirm("Transfer complete")
	m = updateModel(m, keyMsg("d"))
	if len(m.manager.List()) != 1 || strings.Contains(stripANSI(m.View().Content), "test-tunnel") {
		t.Fatal("confirmation must mask both drawing and key events")
	}
}

func TestWizardReturnsToSourceAndSelectsNewTunnel(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyMsg("m"))
	m = updateModel(m, tea.PasteMsg{Content: "dev@example.com:2222"})
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEsc())
	if m.screen != ScreenInputHost || !m.create.picker.manual.Focused() || m.create.picker.manual.Value() != "dev@example.com:2222" {
		t.Fatal("back lost the manual host edit")
	}
	for _, msg := range []tea.Msg{keyEnter(), keyEnter(), tea.PasteMsg{Content: "2020"}, keyEnter(), tea.PasteMsg{Content: "80"}, keyEnter()} {
		m = updateModel(m, msg)
	}
	current, ok := m.list.frame().current()
	if !ok || m.screen != ScreenMain || current.Name != "example.com" || m.list.selected != 1 {
		t.Fatalf("new tunnel wasn't selected: %+v", current)
	}
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyHome}))
	if m.list.selected != 0 {
		t.Fatal("Home did not select first tunnel")
	}
	m = updateModel(m, keyPgDown())
	if m.list.selected != 1 {
		t.Fatal("PgDown did not advance")
	}
}

func TestFilteredHostBackRestoresQuery(t *testing.T) {
	m := newTestModel([]config.Host{{Name: "a"}, {Name: "b"}})
	defer m.Close()
	for _, msg := range []tea.Msg{keyMsg("c"), keyMsg("/"), keyMsg("b"), keyEnter(), keyEsc()} {
		m = updateModel(m, msg)
	}
	if !m.create.picker.filtering || !m.create.picker.filter.Focused() || m.create.picker.filter.Value() != "b" {
		t.Fatal("a hidden filter was left on the host list")
	}
}

func TestTrafficSamplesAtMonitorCadence(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	for i := range 6 {
		m = updateModel(m, tickMsg{at: time.Unix(10, 0).Add(time.Duration(i) * 500 * time.Millisecond)})
	}
	if samples := len(m.list.history[1]); samples != 3 {
		t.Fatalf("got %d samples in three seconds", samples)
	}
}

func TestFileNavigationPreviewAndRefresh(t *testing.T) {
	m := newTestModel(nil)
	defer m.Close()
	m.screen = ScreenSFTP
	m.resize(110, 21)
	m.files.panels[local].files = []sftp.FileEntry{{Name: "a"}, {Name: "b"}}
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
	var lines []string
	for i := range 20 {
		lines = append(lines, fmt.Sprintf("row-%02d", i))
	}
	m.files.drawer = fileDrawer{kind: previewDrawer, text: strings.Join(lines, "\n")}
	m = updateModel(m, keyPgDown())
	if m.files.drawer.offset != m.filePage().layout().previewRows || m.files.panels[local].cursor.index != 2 {
		t.Fatal("preview navigation escaped the drawer")
	}
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
	m.resize(130, 42)
	if !strings.Contains(stripANSI(m.View().Content), "row-19") {
		t.Fatal("last preview line not reachable")
	}
	m = updateModel(m, keyEsc())
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: 'r', Mod: tea.ModCtrl}))
	if !m.files.operation.active {
		t.Fatal("refresh wasn't scheduled")
	}
	m = updateModel(m, sftpRefreshResultMsg{operationID: m.files.operation.id, localFiles: []sftp.FileEntry{{Name: "a"}, {Name: "aa"}, {Name: "b"}}})
	if m.files.panels[local].cursor.index != 3 {
		t.Fatal("refresh selected a different file")
	}
	m = updateModel(m, keyMsg("n"))
	m = updateModel(m, tea.KeyPressMsg(tea.Key{Code: 'u', Mod: tea.ModCtrl}))
	m = updateModel(m, tea.PasteMsg{Content: "report.txt"})
	if m.files.drawer.text != "report.txt" {
		t.Fatal("rename did not accept a pasted basename")
	}
}

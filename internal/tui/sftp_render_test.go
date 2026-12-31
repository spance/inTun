package tui

import (
	"os"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
)

func TestViewSFTPShortcuts(t *testing.T) {
	m := newTestModelWithTunnel()
	defer m.Close()
	m.screen = components.ScreenSFTP
	m.resize(132, 24)
	for _, side := range []browser.Side{browser.Local, browser.Remote} {
		m.files.Focus = side
		panel := m.files.ActivePanel()
		panel.Entries = []sftp.FileEntry{{Name: "docs", IsDir: true}, {Name: "test.txt"}, {Name: "link", Mode: os.ModeSymlink}}
		verb := map[browser.Side]string{browser.Local: "Upload", browser.Remote: "Download"}[side]
		for index, tc := range []struct{ want, absent []string }{
			{[]string{"Parent"}, []string{"Open", verb, "Preview", "Rename"}},
			{[]string{"Open", verb + " Dir", "Rename"}, []string{"Preview", "Parent"}},
			{[]string{verb, "Preview", "Rename"}, []string{"Open", " Dir", "Parent"}},
			{[]string{"Rename"}, []string{verb, "Open", "Preview", "Parent"}},
		} {
			panel.Cursor.Index = index
			footer := stripANSI(m.renderShortcuts(m.list.Frame()))
			for _, label := range append(tc.want, "Close", "Switch", "Navigate") {
				if !strings.Contains(footer, label) {
					t.Errorf("missing %q in %q", label, footer)
				}
			}
			for _, label := range tc.absent {
				if strings.Contains(footer, label) {
					t.Errorf("unexpected %q in %q", label, footer)
				}
			}
		}
	}
}

func TestViewSFTPNoTabBar(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = components.ScreenSFTP
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "test.txt", IsDir: false}}
	m.files.Panels[browser.Remote].Entries = []sftp.FileEntry{{Name: "remote.txt", IsDir: false}}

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
	m.screen = components.ScreenSFTP
	m.files.hostLabel = "user@example.com:22"

	firstLine := strings.Split(stripANSI(m.View().Content), "\n")[0]
	if strings.Count(firstLine, "SFTP") != 1 {
		t.Fatalf("SFTP top bar should not duplicate the mode label: %q", firstLine)
	}
	if !strings.Contains(firstLine, "v1.0.0") {
		t.Fatalf("version tag should remain visible: %q", firstLine)
	}
}

func TestViewSFTPStatusUsesModalMask(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = components.ScreenSFTP
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "panel-local.bin", IsDir: false}}
	m.files.Panels[browser.Remote].Entries = []sftp.FileEntry{{Name: "panel-remote.bin", IsDir: false}}
	m.setStatusConfirm("SFTP upload complete", components.ModalField{Label: "FROM", Value: "/local/test.txt"}, components.ModalField{Label: "TO", Value: "/remote/test.txt"})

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
	m.screen = components.ScreenSFTP
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "old.txt", IsDir: false}}
	m.files.Panels[browser.Remote].Entries = []sftp.FileEntry{}
	m.files.Drawer.Kind = browser.Rename
	m.files.Drawer.Text = "new.txt"
	output := m.View().Content
	clean := stripANSI(output)
	if !strings.Contains(clean, "Rename: new.txt_") {
		t.Error("Should show rename input")
	}
	if !strings.Contains(clean, "Confirm") {
		t.Error("Should show confirm hint")
	}
}

func TestViewSFTPLayoutFitsNarrowWidth(t *testing.T) {
	m := newTestModelWithTunnel()
	m.screen = components.ScreenSFTP
	m.width = 80
	m.height = 20
	m.files.Panels[browser.Local].Dir = "/path/to/a-very-long-local-directory-name"
	m.files.Panels[browser.Remote].Dir = "/home/example/a-very-long-remote-directory-name"
	m.files.Panels[browser.Local].Entries = []sftp.FileEntry{{Name: "very-long-local-file-name-that-needs-truncation.bin", Size: 987654321}}
	m.files.Panels[browser.Remote].Entries = []sftp.FileEntry{{Name: "very-long-remote-file-name-that-needs-truncation.bin", Size: 123456789}}

	clean := stripANSI(m.View().Content)
	for _, line := range strings.Split(clean, "\n") {
		if got := lipgloss.Width(line); got > 80 {
			t.Fatalf("SFTP view line width = %d, want <= 80: %q", got, line)
		}
	}
}

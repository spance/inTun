package tui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/browser"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/tunnels"
	"github.com/spance/intun/internal/tui/wizard"
	"github.com/spance/intun/internal/tunnel"
)

var updateGolden = flag.Bool("update-golden", false, "replace reviewed terminal fixtures")

func TestVisual(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
	}{
		{"notice", 32, 8},
		{"report", 80, 18},
		{"help", 60, 14},
		{"help-short", 32, 8},
		{"hosts", 80, 24},
		{"types", 120, 24},
		{"ports", 80, 18},
		{"focused", 80, 24},
		{"tunnels", 120, 30},
		{"files", 160, 40},
		{"compact", 240, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel([]config.Host{
				{Name: "edge", Hostname: "edge.example.com", User: "test", Port: "22", Labels: []string{"lab"}},
				{Name: "build", Hostname: "build.example.com", User: "test", Port: "2222"},
			})
			defer m.Close()
			switch tc.name {
			case "help", "help-short":
				m.version = "v1.2.0-53-g0123456"
				if tc.name == "help-short" {
					m.list = tunnels.New(&listControlsStub{items: []tunnel.Snapshot{{ID: 1, Status: tunnel.StatusRunning}}})
				}
				m = updateModel(m, keyMsg("?"))
			case "notice":
				m.setStatusConfirm("Upload complete", components.ModalField{Label: "TO", Value: "/data/archive.txt"})
			case "report":
				m.notice = transferNotice(sftpTransferResult{
					request: sftp.SyncRequest{Direction: sftp.SyncDownload, Source: "/data/docs", Target: "/workspace/docs"},
					report: sftp.TransferReport{FilesCopied: 12, BytesCopied: 3 << 20,
						SkippedCount: 1, Skipped: []sftp.SkippedItem{{Path: "latest", Reason: "symbolic link"}}},
				})
			case "hosts":
				m = updateModel(m, keyMsg("c"))
			case "types", "ports":
				m.create = recentRemoteWizard()
				m = updateModel(updateModel(m, keyMsg("c")), keyEnter())
				if tc.name == "ports" {
					m = updateModel(updateModel(m, keyEnter()), keyEnter())
				}
			case "files", "focused":
				m.screen, m.files.hostLabel = components.ScreenSFTP, "test@edge.example.com:22"
				m.files.Panels[browser.Local] = browser.Panel{Dir: "/workspace", Entries: []sftp.FileEntry{
					{Name: "docs", IsDir: true, Mode: os.ModeDir | 0755},
				}}
				m.files.Focus = browser.Remote
				m.files.Panels[browser.Remote] = browser.Panel{Dir: "/data", Entries: []sftp.FileEntry{
					{Name: "archive.txt", Size: 4096, Mode: 0644, ModTime: time.Date(2025, 7, 9, 10, 11, 0, 0, time.UTC)},
					{Name: "current", Mode: os.ModeSymlink | 0777},
				}, Cursor: components.Selection{Index: 1}}
			case "tunnels", "compact":
				m.list = tunnels.New(&listControlsStub{items: []tunnel.Snapshot{
					{ID: 1, Name: "edge", Status: tunnel.StatusRunning, UploadSpeed: 1024, DownloadSpeed: 12 << 20,
						UploadBytes: 7 << 20, DownloadBytes: 23 << 10, LatencyKnown: true, Latency: 8 * time.Millisecond,
						Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "127.0.0.1:8080", RemoteAddr: "[::1]:80"}},
					{ID: 2, Name: "build", Status: tunnel.StatusConnecting,
						Forward: session.ForwardSpec{Type: session.Remote, Protocol: session.UDP, RemoteAddr: "127.0.0.1:5050", LocalAddr: "127.0.0.1:5353"}},
				}})
				m.list.Sample()
				if tc.name == "compact" {
					m = updateModel(m, keyTab())
				}
			}
			m.resize(tc.width, tc.height)
			if tc.name == "help-short" {
				m.handleHelpKey("end")
			}
			checkFixture(t, tc.name, checkedPage(t, m))
		})
	}
}

func recentRemoteWizard() wizard.Model {
	hosts := []config.Host{{Name: "edge.example.com", Hostname: "edge.example.com", User: "test", Port: "22", Labels: []string{"lab"}}}
	return wizard.New(hosts, func(string, session.SSHConfig) []session.ForwardSpec {
		return []session.ForwardSpec{{
			Type: session.Remote, Protocol: session.TCP, LocalAddr: "127.0.0.1:20112", RemoteAddr: "127.0.0.1:1080",
		}}
	})
}

func checkFixture(t *testing.T, name, view string) {
	t.Helper()
	// Skip blank and repeated rows, but retain their positions in the next line number.
	var lines strings.Builder
	var last string
	for i, line := range strings.Split(view, "\n") {
		line = strings.TrimRight(line, " ")
		if line != "" && line != last {
			fmt.Fprintf(&lines, "%02d %s\n", i+1, line)
		}
		last = line
	}
	path := filepath.Join("testdata", name+".golden")
	got := lines.String()
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != got {
		t.Fatalf("render differs from %s:\n%s", path, got)
	}
}

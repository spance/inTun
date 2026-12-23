package sftp

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustPlan(t *testing.T, client *Client, request SyncRequest) SyncPlan {
	t.Helper()
	plan, err := client.Plan(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestPlanIsScopedToSessionAndSummaryIsDetached(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/dir": fakeRemoteDir(), "/dir/link": fakeRemoteSymlink(), "/dir/file": fakeRemoteFile("new")})
	client := NewClient(remote)
	dest := t.TempDir()
	file := filepath.Join(dest, "file")
	if err := os.WriteFile(file, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/dir", Target: dest, Recursive: true})
	summary := plan.Summary()
	summary.Overwrites.Items[0].Path = "other"
	summary.Preflight.Skipped[0].Path = "other"
	again := plan.Summary()
	if again.Overwrites.Items[0].Path != file || again.Preflight.Skipped[0].Path != "/dir/link" {
		t.Fatalf("mutable plan: %+v", again)
	}
	confirmed := plan.Confirmed()
	if !plan.NeedsConfirmation() || confirmed.NeedsConfirmation() {
		t.Fatal("confirmation mutated original plan")
	}
	if _, err := NewClient(remote).Execute(t.Context(), confirmed, nil); err == nil {
		t.Fatal("accepted a foreign plan")
	}
	assertFileContent(t, file, "old")
}

func TestDirectoryRequiresExplicitConfirmationAndPrunesChangedSubtree(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/dir": fakeRemoteDir(), "/dir/sub": fakeRemoteDir(), "/dir/sub/child": fakeRemoteFile("skip"), "/dir/top": fakeRemoteFile("top")})
	client := NewClient(remote)
	dest := t.TempDir()
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/dir", Target: dest, Recursive: true})
	if _, err := client.Execute(t.Context(), plan, nil); !errors.Is(err, ErrSyncConfirmationRequired) {
		t.Fatalf("unconfirmed: %v", err)
	}
	remote.entries["/dir/sub"] = fakeRemoteSymlink()
	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil || report.SkippedCount != 1 || report.FilesCopied != 1 || report.BytesCopied != 3 {
		t.Fatalf("report=%+v err=%v", report, err)
	}
	if _, err := os.Lstat(filepath.Join(dest, "sub")); !os.IsNotExist(err) {
		t.Fatalf("materialized link: %v", err)
	}
	assertFileContent(t, filepath.Join(dest, "top"), "top")
}

func TestDirectoryNeverFollowsLocalTargetLink(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/dir": fakeRemoteDir(), "/dir/file": fakeRemoteFile("new")})
	client := NewClient(remote)
	dest := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dest, link); err != nil {
		t.Skip(err)
	}
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/dir", Target: link, Recursive: true})
	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil || report.SkippedCount != 1 || !strings.Contains(report.Skipped[0].Reason, "symbolic link") {
		t.Fatalf("report=%+v err=%v", report, err)
	}
	if _, err := os.Lstat(filepath.Join(dest, "file")); !os.IsNotExist(err) {
		t.Fatalf("followed target link: %v", err)
	}
}

func TestPlanRejectsUnsafeEntryNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", "a/b", "../x", "a\\b", "a\x00b"} {
		if ValidEntryName(name) {
			t.Errorf("accepted %q", name)
		}
	}
}

type failingSource struct {
	*fakeRemoteFS
	failure error
}

func (fs failingSource) Open(string) (io.ReadCloser, error) { return nil, fs.failure }

func TestExecutionDistinguishesSessionLossFromSkips(t *testing.T) {
	fs := newFakeRemoteFS(map[string]fakeRemoteEntry{"/dir": fakeRemoteDir(), "/dir/file": fakeRemoteFile("new")})
	for _, cause := range []error{os.ErrPermission, io.ErrClosedPipe, context.Canceled} {
		client := NewClient(failingSource{fs, cause})
		plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/dir", Target: t.TempDir(), Recursive: true})
		report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
		if cause == os.ErrPermission {
			if err != nil || report.SkippedCount != 1 {
				t.Fatalf("report=%+v err=%v", report, err)
			}
		} else if !errors.Is(err, cause) || report.HasSkipped() {
			t.Errorf("report=%+v err=%v, want %v", report, err, cause)
		}
	}
}

func TestNewSubtreeSkipsDestinationProbesButNeverAuthorizesLaterConflicts(t *testing.T) {
	source := t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sub/late", "sub/fresh"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	remote := newFakeRemoteFS(nil)
	client := NewClient(remote)
	plan := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: source, Target: "/new", Recursive: true})
	if remote.lstatCalls != 1 {
		t.Fatalf("expected just the root lookup, got %d", remote.lstatCalls)
	}
	if err := remote.MkdirAll("/new/sub"); err != nil {
		t.Fatal(err)
	}
	remote.entries["/new/sub/late"] = fakeRemoteFile("keep")
	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil || report.FilesCopied != 1 || report.SkippedCount != 1 {
		t.Fatalf("report=%+v err=%v", report, err)
	}
	assertRemoteContent(t, remote, "/new/sub/late", "keep")
	assertRemoteContent(t, remote, "/new/sub/fresh", "new")
}

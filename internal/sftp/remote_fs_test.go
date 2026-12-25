package sftp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClientRemoteFSReadCloseRename(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/remote":        fakeRemoteDir(),
		"/remote/b.txt":  fakeRemoteFile("b"),
		"/remote/a.txt":  fakeRemoteFile("a"),
		"/remote/nested": fakeRemoteDir(),
	})
	client := NewClient(remote)

	entries, err := client.ReadRemoteDir(context.Background(), "/remote")
	if err != nil {
		t.Fatal(err)
	}
	if got := entryNames(entries); strings.Join(got, ",") != "nested,a.txt,b.txt" {
		t.Fatalf("remote entries = %v, want sorted dirs-first order", got)
	}

	if err := client.Rename(context.Background(), "/remote/a.txt", "/remote/c.txt"); err != nil {
		t.Fatal(err)
	}
	if _, exists := remote.entries["/remote/a.txt"]; exists {
		t.Fatal("old remote path should be removed after rename")
	}
	if _, exists := remote.entries["/remote/c.txt"]; !exists {
		t.Fatal("new remote path should exist after rename")
	}
	if err := client.Rename(context.Background(), "/remote/c.txt", "/remote/b.txt"); !errors.Is(err, ErrOverwriteConfirmationRequired) {
		t.Fatalf("rename over existing target error = %v", err)
	}
	if _, exists := remote.entries["/remote/c.txt"]; !exists {
		t.Fatal("source should remain after rejected overwrite")
	}

	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if remote.closed != 1 {
		t.Fatalf("remote close count = %d, want 1", remote.closed)
	}
}

func TestSyncConflictPrunesOnlyBlockedSubtree(t *testing.T) {
	fs := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/src":                   fakeRemoteDir(),
		"/src/bad":               fakeRemoteDir(),
		"/src/bad/child":         fakeRemoteDir(),
		"/src/bad/child/skipped": fakeRemoteFile("skip"),
		"/src/bad-other":         fakeRemoteDir(),
		"/src/bad-other/keep":    fakeRemoteFile("keep"),
		"/src/top":               fakeRemoteFile("top"),
	})
	dst := t.TempDir()
	if err := os.WriteFile(filepath.Join(dst, "bad"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	client := NewClient(fs)
	defer client.Close()
	plan, err := client.Plan(t.Context(), SyncRequest{Direction: SyncDownload, Source: "/src", Target: dst, Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"top": "top", "bad-other/keep": "keep"} {
		data, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil || string(data) != want {
			t.Errorf("sibling %s: got %q, err=%v", name, data, err)
		}
	}
	if report.SkippedCount != 1 || report.Skipped[0].Path != "/src/bad" {
		t.Fatalf("expected one diagnostic for the blocked subtree: %+v", report)
	}
}

func TestDownloadDirCopiesRegularFilesAndSkipsRemoteSpecials(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/src":                fakeRemoteDir(),
		"/src/file.txt":       fakeRemoteFile("hello"),
		"/src/link":           fakeRemoteSymlink(),
		"/src/sub":            fakeRemoteDir(),
		"/src/sub/nested.txt": fakeRemoteFile("nested"),
	})
	client := NewClient(remote)
	localRoot := filepath.Join(t.TempDir(), "download")
	var progress []progressSample

	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/src", Target: localRoot, Recursive: true})
	report, err := client.Execute(t.Context(), plan.Confirmed(), func(done, total int64, file string) {
		progress = append(progress, progressSample{done: done, total: total, file: file})
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, filepath.Join(localRoot, "file.txt"), "hello")
	assertFileContent(t, filepath.Join(localRoot, "sub", "nested.txt"), "nested")
	if _, err := os.Lstat(filepath.Join(localRoot, "link")); !os.IsNotExist(err) {
		t.Fatalf("remote symlink should not be materialized locally, stat error=%v", err)
	}
	if report.SkippedCount != 1 || !strings.Contains(report.Skipped[0].Reason, "symbolic link") {
		t.Fatalf("download report = %#v, want one symbolic link skip", report)
	}
	last := progress[len(progress)-1]
	if last.done != 11 || last.total != 11 {
		t.Fatalf("last progress = %#v, want 11/11 total bytes", last)
	}
}

func TestUploadDirCopiesRegularFilesAndSkipsLocalSymlink(t *testing.T) {
	localRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(localRoot, "file.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(localRoot, "sub")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "nested.txt"), []byte("nested"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(localRoot, "file.txt"), filepath.Join(localRoot, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	remote := newFakeRemoteFS(nil)
	client := NewClient(remote)
	var progress []progressSample

	plan := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: localRoot, Target: "/dst", Recursive: true})
	report, err := client.Execute(t.Context(), plan.Confirmed(), func(done, total int64, file string) {
		progress = append(progress, progressSample{done: done, total: total, file: file})
	})
	if err != nil {
		t.Fatal(err)
	}

	assertRemoteContent(t, remote, "/dst/file.txt", "hello")
	assertRemoteContent(t, remote, "/dst/sub/nested.txt", "nested")
	if _, exists := remote.entries["/dst/link"]; exists {
		t.Fatal("local symlink should not be uploaded")
	}
	if report.SkippedCount != 1 || !strings.Contains(report.Skipped[0].Reason, "symbolic link") {
		t.Fatalf("upload report = %#v, want one symbolic link skip", report)
	}
	last := progress[len(progress)-1]
	if last.done != 11 || last.total != 11 {
		t.Fatalf("last progress = %#v, want 11/11 total bytes", last)
	}
}

func TestUploadDirRejectsRemoteFileTarget(t *testing.T) {
	localRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(localRoot, "file.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/dst": fakeRemoteFile("existing"),
	})
	client := NewClient(remote)

	plan := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: localRoot, Target: "/dst", Recursive: true})
	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.SkippedCount != 1 || !strings.Contains(report.Skipped[0].Reason, "target exists as file") {
		t.Fatalf("upload target report = %#v, want file target skip", report)
	}
	assertRemoteContent(t, remote, "/dst", "existing")
	if _, exists := remote.entries["/dst/file.txt"]; exists {
		t.Fatal("upload should not write children under a non-directory target")
	}
}

func TestDirectoryOverwriteReportsWithRemoteFS(t *testing.T) {
	localRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(localRoot, "file.txt"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/dst":              fakeRemoteDir(),
		"/dst/file.txt":     fakeRemoteFile("remote"),
		"/src":              fakeRemoteDir(),
		"/src/existing.txt": fakeRemoteFile("remote"),
	})
	client := NewClient(remote)

	uploadReport := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: localRoot, Target: "/dst", Recursive: true}).Summary().Overwrites
	if uploadReport.Count != 1 || uploadReport.Items[0].Path != "/dst/file.txt" {
		t.Fatalf("upload overwrite report = %#v, want /dst/file.txt", uploadReport)
	}

	localTarget := filepath.Join(t.TempDir(), "download")
	if err := os.Mkdir(localTarget, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localTarget, "existing.txt"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	downloadReport := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/src", Target: localTarget, Recursive: true}).Summary().Overwrites
	if downloadReport.Count != 1 || downloadReport.Items[0].Path != filepath.Join(localTarget, "existing.txt") {
		t.Fatalf("download overwrite report = %#v, want local existing file", downloadReport)
	}
}

type progressSample struct {
	done  int64
	total int64
	file  string
}

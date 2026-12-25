package sftp

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDownloadRequiresOverwriteConfirmationAndCommitsAtomically(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/remote/file.txt": fakeRemoteFile("new-content"),
	})
	client := NewClient(remote)
	target := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(target, []byte("old-content"), 0600); err != nil {
		t.Fatal(err)
	}

	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/remote/file.txt", Target: target})
	_, err := client.Execute(t.Context(), plan, nil)
	if !errors.Is(err, ErrOverwriteConfirmationRequired) {
		t.Fatalf("Download error = %v", err)
	}
	assertAtomicFileContent(t, target, "old-content")

	_, err = client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil {
		t.Fatal(err)
	}
	assertAtomicFileContent(t, target, "new-content")
	if matches, _ := filepath.Glob(filepath.Join(filepath.Dir(target), ".*.intun-*")); len(matches) != 0 {
		t.Fatalf("temporary local files remain: %v", matches)
	}
}

func TestUploadRequiresOverwriteConfirmationAndAtomicRemoteReplace(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/remote":          fakeRemoteDir(),
		"/remote/file.txt": fakeRemoteFile("old-content"),
	})
	client := NewClient(remote)
	source := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(source, []byte("new-content"), 0600); err != nil {
		t.Fatal(err)
	}

	plan := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: source, Target: "/remote/file.txt"})
	_, err := client.Execute(t.Context(), plan, nil)
	if !errors.Is(err, ErrOverwriteConfirmationRequired) {
		t.Fatalf("Upload error = %v", err)
	}
	if got := string(remote.entries["/remote/file.txt"].data); got != "old-content" {
		t.Fatalf("remote content = %q", got)
	}

	_, err = client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(remote.entries["/remote/file.txt"].data); got != "new-content" {
		t.Fatalf("remote content = %q", got)
	}
	for remotePath := range remote.entries {
		if strings.Contains(remotePath, ".intun-") {
			t.Fatalf("temporary remote file remains: %s", remotePath)
		}
	}
}

func TestUploadRefusesUnsafeRemoteOverwriteWithoutPosixRename(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/remote":          fakeRemoteDir(),
		"/remote/file.txt": fakeRemoteFile("old-content"),
	})
	remote.posixRename = false
	client := NewClient(remote)
	source := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(source, []byte("new-content"), 0600); err != nil {
		t.Fatal(err)
	}

	plan := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: source, Target: "/remote/file.txt"})
	_, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if !errors.Is(err, ErrAtomicRemoteReplaceUnsupported) {
		t.Fatalf("Upload error = %v", err)
	}
	if got := string(remote.entries["/remote/file.txt"].data); got != "old-content" {
		t.Fatalf("remote content = %q", got)
	}
}

func TestExecuteSyncPlanDoesNotTraverseRemoteTreeAgain(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/remote":          fakeRemoteDir(),
		"/remote/file.txt": fakeRemoteFile("content"),
	})
	client := NewClient(remote)
	plan, err := client.Plan(t.Context(), SyncRequest{Direction: SyncDownload, Source: "/remote", Target: filepath.Join(t.TempDir(), "download"), Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	readDirCalls := remote.readDirCalls
	if _, err := client.Execute(t.Context(), plan.Confirmed(), nil); err != nil {
		t.Fatal(err)
	}
	if remote.readDirCalls != readDirCalls {
		t.Fatalf("ExecuteSyncPlan traversed remote tree again: before=%d after=%d", readDirCalls, remote.readDirCalls)
	}
}

func TestExecuteSyncPlanOnlyOverwritesTargetsApprovedByPlan(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/remote":       fakeRemoteDir(),
		"/remote/a.txt": fakeRemoteFile("new-a"),
		"/remote/b.txt": fakeRemoteFile("new-b"),
	})
	client := NewClient(remote)
	localDir := t.TempDir()
	aPath := filepath.Join(localDir, "a.txt")
	bPath := filepath.Join(localDir, "b.txt")
	if err := os.WriteFile(aPath, []byte("old-a"), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := client.Plan(t.Context(), SyncRequest{Direction: SyncDownload, Source: "/remote", Target: localDir, Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bPath, []byte("appeared-after-confirmation"), 0600); err != nil {
		t.Fatal(err)
	}

	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil {
		t.Fatal(err)
	}
	assertAtomicFileContent(t, aPath, "new-a")
	assertAtomicFileContent(t, bPath, "appeared-after-confirmation")
	if !report.HasSkipped() {
		t.Fatal("new overwrite risk should be skipped and reported")
	}
}

func TestInstallLocalFileNeverReplacesExistingTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.tmp")
	target := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(source, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := installLocalFile(source, target); err == nil {
		t.Fatal("exclusive install should fail when target exists")
	}
	assertAtomicFileContent(t, target, "old")
}

func TestRenameLocalNoReplacePreservesExistingTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	target := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(source, []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("target"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := RenameLocalNoReplace(source, target); err == nil {
		t.Fatal("rename should reject an existing target")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "target" {
		t.Fatalf("target content = %q, want target", data)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("source should remain after rejected rename: %v", err)
	}
}

func TestCloseInterruptsBlockedOperation(t *testing.T) {
	remote := newBlockingRemoteFS()
	client := NewClient(remote)
	target := filepath.Join(t.TempDir(), "target")
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/blocked", Target: target})
	downloadDone := make(chan error, 1)
	go func() {
		_, err := client.Execute(t.Context(), plan, nil)
		downloadDone <- err
	}()
	<-remote.openStarted

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.CloseContext(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-downloadDone:
	case <-time.After(time.Second):
		t.Fatal("blocked SFTP operation did not exit after Close")
	}
}

func assertAtomicFileContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("%s content = %q, want %q", path, data, want)
	}
}

type blockingRemoteFS struct {
	openStarted chan struct{}
	closed      chan struct{}
	closeOnce   sync.Once
}

func newBlockingRemoteFS() *blockingRemoteFS {
	return &blockingRemoteFS{openStarted: make(chan struct{}), closed: make(chan struct{})}
}

func (f *blockingRemoteFS) Getwd() (string, error) { return "/", nil }

func (f *blockingRemoteFS) Close() error {
	f.closeOnce.Do(func() { close(f.closed) })
	return nil
}

func (f *blockingRemoteFS) Open(string) (io.ReadCloser, error) {
	close(f.openStarted)
	<-f.closed
	return nil, errors.New("closed")
}

func (f *blockingRemoteFS) Rename(string, string) error           { return nil }
func (f *blockingRemoteFS) PosixRename(string, string) error      { return nil }
func (f *blockingRemoteFS) HasExtension(string) (string, bool)    { return "", false }
func (f *blockingRemoteFS) Create(string) (io.WriteCloser, error) { return nil, errors.New("blocked") }
func (f *blockingRemoteFS) Remove(string) error                   { return nil }
func (f *blockingRemoteFS) MkdirAll(string) error                 { return nil }
func (f *blockingRemoteFS) Lstat(string) (os.FileInfo, error) {
	return fakeRemoteFile("wait").info, nil
}
func (f *blockingRemoteFS) ReadDirContext(context.Context, string) ([]os.FileInfo, error) {
	return nil, errors.New("blocked")
}

package sftp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUploadDoesNotReplaceChangedDestination(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(source, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	req := SyncRequest{Direction: SyncUpload, Source: source, Target: "/file"}
	remote := newFakeRemoteFS(nil)
	client := NewClient(remote)
	plan := mustPlan(t, client, req)
	if plan.NeedsConfirmation() {
		t.Fatal("unexpected prompt on new file")
	}
	_, err := client.Execute(t.Context(), plan, func(int64, int64, string) {
		remote.entries["/file"] = fakeRemoteFile("appeared after preflight")
	})
	if !errors.Is(err, ErrOverwriteConfirmationRequired) {
		t.Fatalf("err=%v", err)
	}
	assertRemoteContent(t, remote, "/file", "appeared after preflight")

	plan = mustPlan(t, client, req)
	_, err = client.Execute(t.Context(), plan.Confirmed(), func(int64, int64, string) {
		remote.entries["/file"] = fakeRemoteSymlink()
	})
	if err == nil || remote.entries["/file"].info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("replaced a link: %v", err)
	}
	for name := range remote.entries {
		if strings.Contains(name, ".intun-") {
			t.Errorf("temporary file %s remains", name)
		}
	}
}

func TestCanceledDirectoryCopyReportsChunksAndPreservesDestination(t *testing.T) {
	data := strings.Repeat("x", 3*transferBufferSize)
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/src": fakeRemoteDir(), "/src/file": fakeRemoteFile(data)})
	client := NewClient(remote)
	dest := t.TempDir()
	target := filepath.Join(dest, "file")
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/src", Target: dest, Recursive: true})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls int
	report, err := client.Execute(ctx, plan.Confirmed(), func(done, total int64, file string) {
		calls++
		if done != int64(calls*transferBufferSize) || total != int64(len(data)) || file != "file" {
			t.Errorf("progress %s: %d/%d", file, done, total)
		}
		if calls == 2 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || calls != 2 || report.FilesCopied != 0 || report.BytesCopied != 0 {
		t.Fatalf("report=%+v calls=%d err=%v", report, calls, err)
	}
	assertFileContent(t, target, "old")
	if entries, err := os.ReadDir(dest); err != nil || len(entries) != 1 {
		t.Fatalf("entries=%v err=%v", entries, err)
	}
}

func TestTruncatedSourceCannotReplaceTarget(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/file": fakeRemoteFile("content")})
	client := NewClient(remote)
	dest := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(dest, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/file", Target: dest})
	file := remote.entries["/file"]
	file.data = file.data[:1]
	remote.entries["/file"] = file
	if _, err := client.Execute(t.Context(), plan.Confirmed(), nil); err == nil {
		t.Fatal("accepted a short read")
	}
	assertFileContent(t, dest, "old")
}

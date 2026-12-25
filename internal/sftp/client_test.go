package sftp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

type shortWriter struct {
	bytes.Buffer
}

func (w *shortWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return w.Buffer.Write(p[:len(p)-1])
}

func TestCopyWithContextDetectsShortWrite(t *testing.T) {
	src := bytes.NewReader([]byte("hello"))
	var dst shortWriter

	err := copyWithContext(context.Background(), src, &dst, make([]byte, transferBufferSize), src.Size(), nil)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("copyWithContext error = %v, want io.ErrShortWrite", err)
	}
}

func TestIsBinaryBytes(t *testing.T) {
	if isBinaryBytes([]byte("hello world")) {
		t.Error("plain text should not be binary")
	}
	if !isBinaryBytes([]byte("hello\x00world")) {
		t.Error("string with null byte should be binary")
	}
}

func TestProgressInfoSnapshot(t *testing.T) {
	progress := NewProgressInfo("initial.txt", 100)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := int64(0); i < 100; i++ {
			progress.Update(i, 100, "current.txt")
		}
	}()
	go func() {
		defer wg.Done()
		for i := int64(0); i < 100; i++ {
			progress.SetSpeed(i)
			_ = progress.Snapshot()
		}
	}()
	wg.Wait()

	snapshot := progress.Snapshot()
	if snapshot.File != "current.txt" {
		t.Fatalf("File = %q, want current.txt", snapshot.File)
	}
	if snapshot.Total != 100 {
		t.Fatalf("Total = %d, want 100", snapshot.Total)
	}
	if !snapshot.Active {
		t.Fatal("progress should remain active")
	}
}

func TestJoinRemotePath(t *testing.T) {
	tests := []struct {
		base  string
		parts []string
		want  string
	}{
		{base: "/", parts: []string{"file.txt"}, want: "/file.txt"},
		{base: "/home/user", parts: []string{"file.txt"}, want: "/home/user/file.txt"},
		{base: "/home/user/", parts: []string{"/dir/", "file.txt"}, want: "/home/user/dir/file.txt"},
		{base: "/home/user", parts: []string{"dir\\file.txt"}, want: "/home/user/dir/file.txt"},
		{base: "", parts: []string{"dir", "file.txt"}, want: "/dir/file.txt"},
		{base: "/", parts: nil, want: "/"},
	}

	for _, tt := range tests {
		got := JoinRemotePath(tt.base, tt.parts...)
		if got != tt.want {
			t.Fatalf("JoinRemotePath(%q, %v) = %q, want %q", tt.base, tt.parts, got, tt.want)
		}
	}
}

func TestRemotePathHelpers(t *testing.T) {
	if got := RemoteDir("/home/user/project"); got != "/home/user" {
		t.Fatalf("RemoteDir = %q, want /home/user", got)
	}
	if got := RemoteDir("/"); got != "/" {
		t.Fatalf("RemoteDir root = %q, want /", got)
	}
	if got := RemoteBase("/home/user/file.txt"); got != "file.txt" {
		t.Fatalf("RemoteBase = %q, want file.txt", got)
	}

}

func TestCheckCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := checkCanceled(ctx); err != context.Canceled {
		t.Fatalf("checkCanceled = %v, want context.Canceled", err)
	}
	if err := checkCanceled(context.Background()); err != nil {
		t.Fatalf("uncancelled context returned %v", err)
	}
}

func TestTransferReportLimitsSkippedDetails(t *testing.T) {
	var report TransferReport
	for i := 0; i < 7; i++ {
		report.addSkipped("file", "permission denied")
	}

	if report.SkippedCount != 7 {
		t.Fatalf("SkippedCount = %d, want 7", report.SkippedCount)
	}
	if len(report.Skipped) != maxSkippedDetails {
		t.Fatalf("stored skipped details = %d, want %d", len(report.Skipped), maxSkippedDetails)
	}
	if !report.HasSkipped() {
		t.Fatal("report should indicate skipped items")
	}
}

func TestOverwriteReportLimitsExistingDetails(t *testing.T) {
	var report OverwriteReport
	for i := 0; i < 7; i++ {
		report.addExisting("file", "file")
	}

	if report.Count != 7 {
		t.Fatalf("Count = %d, want 7", report.Count)
	}
	if len(report.Items) != maxExistingDetails {
		t.Fatalf("stored existing details = %d, want %d", len(report.Items), maxExistingDetails)
	}
	if !report.HasOverwrites() {
		t.Fatal("report should indicate overwrite risk")
	}
}

func TestClientMethodsRespectCanceledContextBeforeRemoteIO(t *testing.T) {
	client := NewClient(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := client.ReadRemoteDir(ctx, "/remote"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ReadRemoteDir error = %v, want context.Canceled", err)
	}

	if _, err := client.Preview(ctx, "/remote/file"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Preview error = %v, want context.Canceled", err)
	}
	if err := client.Rename(ctx, "/old", "/new"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Rename error = %v, want context.Canceled", err)
	}
	if _, err := client.Plan(ctx, SyncRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Plan error = %v", err)
	}
	if _, err := client.Execute(ctx, SyncPlan{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute error = %v", err)
	}
}

func TestReportDefaultReasons(t *testing.T) {
	var transferReport TransferReport
	transferReport.addSkipped("/tmp/file", "")
	if transferReport.Skipped[0].Reason != "skipped" {
		t.Fatalf("empty skipped reason = %q, want default", transferReport.Skipped[0].Reason)
	}

	var overwriteReport OverwriteReport
	overwriteReport.addExisting("/remote/file", "")
	if overwriteReport.Items[0].Kind != "existing target" {
		t.Fatalf("empty overwrite kind = %q, want default", overwriteReport.Items[0].Kind)
	}
}

func TestCopyWithContextCancelsBetweenChunks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	src := bytes.NewReader(bytes.Repeat([]byte("x"), 96*1024))
	var dst bytes.Buffer
	err := copyWithContext(ctx, src, &dst, make([]byte, transferBufferSize), src.Size(), func(int64) {
		cancel()
	})
	if err != context.Canceled {
		t.Fatalf("copyWithContext error = %v, want context.Canceled", err)
	}
	if dst.Len() == 0 {
		t.Fatal("expected first chunk to be copied before cancellation")
	}
	if dst.Len() >= 96*1024 {
		t.Fatalf("copy should stop before full input, copied %d", dst.Len())
	}
}

func TestProgressInfoUpdateAndActive(t *testing.T) {
	progress := NewProgressInfo("file.txt", 10)
	progress.Update(7, 10, "file.txt")
	progress.SetActive(false)

	snapshot := progress.Snapshot()
	if snapshot.Done != 7 {
		t.Fatalf("Done = %d, want 7", snapshot.Done)
	}
	if snapshot.Active {
		t.Fatal("SetActive(false) should mark progress inactive")
	}
}

type closeRecorder struct {
	closed chan struct{}
}

func (c closeRecorder) Close() error {
	close(c.closed)
	return nil
}

func TestCloseOnCancelClosesResource(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	closed := make(chan struct{})
	stopWatching := closeOnCancel(ctx, closeRecorder{closed: closed})
	cancel()

	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("resource was not closed after context cancellation")
	}
	stopWatching()
}

func TestCloseOnCancelStopPreventsClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	closed := make(chan struct{})
	stopWatching := closeOnCancel(ctx, closeRecorder{closed: closed})
	stopWatching()
	time.Sleep(10 * time.Millisecond)
	cancel()

	select {
	case <-closed:
		t.Fatal("resource should not close after watcher is stopped")
	case <-time.After(20 * time.Millisecond):
	}
}

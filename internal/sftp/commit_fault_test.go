package sftp

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Exercise the real staging and cleanup paths without exhausting the host disk.
type fullDisk struct {
	syncEndpoint
	phase string
}

type shortDiskWriter struct{ stagedFile }

func (w shortDiskWriter) Write(p []byte) (int, error) {
	n, err := w.stagedFile.Write(p[:len(p)/2])
	if err != nil {
		return n, err
	}
	return n, syscall.ENOSPC
}

type fullDiskOnClose struct{ stagedFile }

func (w fullDiskOnClose) Close() error {
	return errors.Join(w.stagedFile.Close(), syscall.ENOSPC)
}

func (d fullDisk) stage(e syncEntry) (stagedFile, error) {
	f, err := d.syncEndpoint.stage(e)
	if err != nil {
		return f, err
	}
	switch d.phase {
	case "flush":
		f.flush = func() error { return syscall.ENOSPC }
	case "close":
		f.WriteCloser = fullDiskOnClose{f}
	case "write":
		f.WriteCloser = shortDiskWriter{f}
	}
	return f, nil
}

func TestDiskFullPreservesApprovedTarget(t *testing.T) {
	for _, direction := range []SyncDirection{SyncUpload, SyncDownload} {
		name := "upload"
		phases := []string{"write", "close"}
		if direction == SyncDownload {
			name = "download"
			phases = append(phases, "flush")
		}
		for _, phase := range phases {
			t.Run(name+"/"+phase, func(t *testing.T) {
				local := filepath.Join(t.TempDir(), "file")
				if err := os.WriteFile(local, []byte("local"), 0600); err != nil {
					t.Fatal(err)
				}
				remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/file": fakeRemoteFile("remote")})
				req := SyncRequest{Direction: direction, Source: local, Target: "/file"}
				if direction == SyncDownload {
					req.Source, req.Target = req.Target, req.Source
				}
				plan := mustPlan(t, NewClient(remote), req)
				src, dst := syncEndpoints(remote, direction)
				run := syncRun{src: src, dst: fullDisk{dst, phase}}
				err := run.apply(t.Context(), plan.manifest.entries[0], true)
				if !errors.Is(err, syscall.ENOSPC) {
					t.Fatalf("expected disk full, got %v", err)
				}
				assertRemoteContent(t, remote, "/file", "remote")
				assertFileContent(t, local, "local")
				assertNoRemoteStage(t, remote)
				if files, err := os.ReadDir(filepath.Dir(local)); err != nil || len(files) != 1 {
					t.Fatalf("staging leak: local=%v err=%v", files, err)
				}
			})
		}
	}
}

func TestOverwriteDoesNotRecreateRemovedFile(t *testing.T) {
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/file": fakeRemoteFile("new")})
	client := NewClient(remote)
	dst := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(dst, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	plan := mustPlan(t, client, SyncRequest{Direction: SyncDownload, Source: "/file", Target: dst})
	_, err := client.Execute(t.Context(), plan.Confirmed(), func(int64, int64, string) {
		if err := os.Remove(dst); err != nil {
			t.Fatal(err)
		}
	})
	if err == nil || !strings.Contains(err.Error(), "destination changed") {
		t.Fatalf("expected conflict after deletion, got %v", err)
	}
	if files, err := os.ReadDir(filepath.Dir(dst)); err != nil || len(files) != 0 {
		t.Fatalf("unexpected files after deletion: %v, err=%v", files, err)
	}
}

func TestSameSizeDestinationEditDuringCopy(t *testing.T) {
	local := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(local, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/file": fakeRemoteFile("old")})
	client := NewClient(remote)
	plan := mustPlan(t, client, SyncRequest{Direction: SyncUpload, Source: local, Target: "/file"})
	_, err := client.Execute(t.Context(), plan.Confirmed(), func(int64, int64, string) {
		newer := fakeRemoteFile("new")
		newer.info.modTime = time.Unix(42, 0)
		remote.entries["/file"] = newer
	})
	if err == nil {
		t.Fatal("replaced a modified file")
	}
	assertNoRemoteStage(t, remote)
	assertRemoteContent(t, remote, "/file", "new")
}

func assertNoRemoteStage(t *testing.T, remote *fakeRemoteFS) {
	t.Helper()
	for name := range remote.entries {
		if strings.HasPrefix(filepath.Base(name), ".intun-") {
			t.Fatalf("temporary file %q remains", name)
		}
	}
}

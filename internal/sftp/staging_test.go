package sftp

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTransferFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows local files do not have POSIX mode bits")
	}
	for _, tc := range []struct {
		name     string
		existing os.FileMode
		want     os.FileMode
	}{
		{"new private file", 0, 0600},
		{"private overwrite", 0600, 0600},
		{"executable overwrite", 0750, 0750},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(local, []byte("upload"), 0600); err != nil {
				t.Fatal(err)
			}
			remote := newFakeRemoteFS(nil)
			client := NewClient(remote)
			if tc.existing != 0 {
				entry := fakeRemoteFile("old")
				entry.info.mode = tc.existing
				remote.entries["/file"] = entry
			}
			upload := SyncRequest{Direction: SyncUpload, Source: local, Target: "/file"}
			if _, err := client.Execute(t.Context(), mustPlan(t, client, upload).Confirmed(), nil); err != nil {
				t.Fatal(err)
			}
			if mode := remote.entries["/file"].info.mode; mode != tc.want {
				t.Errorf("upload mode = %04o, want %04o", mode, tc.want)
			}
			entry := fakeRemoteFile("download")
			entry.info.mode = 0600
			remote.entries["/file"] = entry
			if tc.existing == 0 {
				if err := os.Remove(local); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Chmod(local, tc.existing); err != nil {
				t.Fatal(err)
			}
			download := SyncRequest{Direction: SyncDownload, Source: "/file", Target: local}
			if _, err := client.Execute(t.Context(), mustPlan(t, client, download).Confirmed(), nil); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(local)
			if err != nil {
				t.Fatal(err)
			}
			if mode := info.Mode().Perm(); mode != tc.want {
				t.Errorf("download mode = %04o, want %04o", mode, tc.want)
			}
		})
	}
}

func TestTransferMaximumBasename(t *testing.T) {
	name := strings.Repeat("x", 255)
	local := filepath.Join(t.TempDir(), name)
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/" + name: fakeRemoteFile("data")})
	client := NewClient(remote)
	download := SyncRequest{Direction: SyncDownload, Source: "/" + name, Target: local}
	if _, err := client.Execute(t.Context(), mustPlan(t, client, download), nil); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, local, "data")
	upload := SyncRequest{Direction: SyncUpload, Source: local, Target: "/" + name}
	if _, err := client.Execute(t.Context(), mustPlan(t, client, upload).Confirmed(), nil); err != nil {
		t.Fatal(err)
	}
	assertRemoteContent(t, remote, upload.Target, "data")
}

func TestUploadPermissionFailurePreservesTarget(t *testing.T) {
	local := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(local, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	entry := fakeRemoteFile("old")
	entry.info.mode = 0600
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/file": entry})
	remote.chmodErr = os.ErrPermission
	client := NewClient(remote)
	req := SyncRequest{Direction: SyncUpload, Source: local, Target: "/file"}
	_, err := client.Execute(t.Context(), mustPlan(t, client, req).Confirmed(), nil)
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("permission failure = %v", err)
	}
	for name := range remote.entries {
		if strings.HasPrefix(filepath.Base(name), ".intun-") {
			t.Errorf("temporary file %q remains", name)
		}
	}
	assertRemoteContent(t, remote, "/file", "old")
}

func TestUploadRejectsPermissionChangesDuringCopy(t *testing.T) {
	local := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(local, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	remote := newFakeRemoteFS(map[string]fakeRemoteEntry{"/file": fakeRemoteFile("old")})
	client := NewClient(remote)
	req := SyncRequest{Direction: SyncUpload, Source: local, Target: "/file"}
	plan := mustPlan(t, client, req).Confirmed()
	_, err := client.Execute(t.Context(), plan, func(int64, int64, string) {
		entry := remote.entries["/file"]
		entry.info.mode = 0600
		remote.entries["/file"] = entry
	})
	if err == nil || remote.entries["/file"].info.mode != 0600 {
		t.Fatalf("overrode a concurrent permission change: %v", err)
	}
	assertRemoteContent(t, remote, "/file", "old")
}

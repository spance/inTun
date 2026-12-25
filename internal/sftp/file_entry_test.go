package sftp

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadLocalDir(t *testing.T) {
	tmpDir := t.TempDir()
	os.Mkdir(filepath.Join(tmpDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(tmpDir, "file.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(tmpDir, ".hidden"), []byte("hidden"), 0644)

	entries, err := ReadLocalDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadLocalDir failed: %v", err)
	}

	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}

	found := map[string]bool{}
	for _, e := range entries {
		found[e.Name] = true
		if e.Name == "subdir" && !e.IsDir {
			t.Error("subdir should be a directory")
		}
		if e.Name == "file.txt" && e.IsDir {
			t.Error("file.txt should not be a directory")
		}
	}
	if !found["subdir"] || !found["file.txt"] || !found[".hidden"] {
		t.Error("missing expected entries")
	}
}

func TestSortEntries(t *testing.T) {
	entries := []FileEntry{
		{Name: "b.txt", IsDir: false},
		{Name: "adir", IsDir: true},
		{Name: "zdir", IsDir: true},
		{Name: "a.txt", IsDir: false},
	}
	sortEntries(entries)

	if entries[0].Name != "adir" || entries[1].Name != "zdir" {
		t.Errorf("directories should come first, got order: %v", entryNames(entries))
	}
	if entries[2].Name != "a.txt" || entries[3].Name != "b.txt" {
		t.Errorf("files should be sorted alphabetically, got order: %v", entryNames(entries))
	}
}

func entryNames(entries []FileEntry) []string {
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name
	}
	return names
}

func TestReadLocalDirEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	entries, err := ReadLocalDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadLocalDir failed: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("empty dir should have 0 entries, got %d", len(entries))
	}
}

func TestReadLocalDirRename(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "old.txt"), []byte("data"), 0644)
	os.Rename(filepath.Join(tmpDir, "old.txt"), filepath.Join(tmpDir, "new.txt"))
	entries, err := ReadLocalDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadLocalDir failed: %v", err)
	}
	found := map[string]bool{}
	for _, e := range entries {
		found[e.Name] = true
	}
	if found["old.txt"] {
		t.Error("old.txt should not exist after rename")
	}
	if !found["new.txt"] {
		t.Error("new.txt should exist after rename")
	}
}

type modeInfo struct {
	mode fs.FileMode
	dir  bool
}

func (m modeInfo) Name() string       { return "entry" }
func (m modeInfo) Size() int64        { return 1 }
func (m modeInfo) Mode() fs.FileMode  { return m.mode }
func (m modeInfo) ModTime() time.Time { return time.Time{} }
func (m modeInfo) IsDir() bool        { return m.dir }
func (m modeInfo) Sys() interface{}   { return nil }

func TestIsSyncableRegularFile(t *testing.T) {
	if !isSyncableRegularFile(modeInfo{mode: 0644}) {
		t.Fatal("regular files should be syncable")
	}
	if isSyncableRegularFile(modeInfo{mode: os.ModeSymlink}) {
		t.Fatal("symlinks should be skipped by recursive sync")
	}
	if isSyncableRegularFile(modeInfo{mode: os.ModeSocket}) {
		t.Fatal("sockets should be skipped by recursive sync")
	}
	if isSyncableRegularFile(modeInfo{mode: os.ModeDir, dir: true}) {
		t.Fatal("directories are handled separately")
	}
	if isSyncableRegularFile(nil) {
		t.Fatal("nil file info should not be syncable")
	}
	if got := fileInfoKind(modeInfo{mode: os.ModeSymlink}); got != "symbolic link" {
		t.Fatalf("symlink skip reason = %q", got)
	}
}

func TestFileEntryKindClassifiesAllKnownTypes(t *testing.T) {
	tests := []struct {
		name  string
		entry FileEntry
		want  string
	}{
		{name: "directory", entry: FileEntry{IsDir: true, Mode: os.ModeDir}, want: "directory"},
		{name: "file", entry: FileEntry{Mode: 0644}, want: "file"},
		{name: "symlink", entry: FileEntry{Mode: os.ModeSymlink}, want: "symbolic link"},
		{name: "socket", entry: FileEntry{Mode: os.ModeSocket}, want: "socket"},
		{name: "device", entry: FileEntry{Mode: os.ModeDevice}, want: "device file"},
		{name: "pipe", entry: FileEntry{Mode: os.ModeNamedPipe}, want: "named pipe"},
		{name: "irregular", entry: FileEntry{Mode: os.ModeIrregular}, want: "irregular file"},
		{name: "zero-mode", entry: FileEntry{}, want: "file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FileEntryKind(tt.entry); got != tt.want {
				t.Fatalf("FileEntryKind = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNonRegularFileReasonClassifiesCommonTypes(t *testing.T) {
	tests := []struct {
		name string
		mode fs.FileMode
		want string
	}{
		{name: "symlink", mode: os.ModeSymlink, want: "symbolic link"},
		{name: "socket", mode: os.ModeSocket, want: "socket"},
		{name: "device", mode: os.ModeDevice, want: "device file"},
		{name: "named-pipe", mode: os.ModeNamedPipe, want: "named pipe"},
		{name: "irregular", mode: os.ModeIrregular, want: "irregular file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fileInfoKind(modeInfo{mode: tt.mode})
			if got != tt.want {
				t.Fatalf("fileInfoKind(%v) = %q, want %q", tt.mode, got, tt.want)
			}
		})
	}
}

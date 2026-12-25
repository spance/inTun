package sftp

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

type splitPreviewFS struct {
	*fakeRemoteFS
	opened int
}

func (f *splitPreviewFS) Open(path string) (io.ReadCloser, error) {
	f.opened++
	r, err := f.fakeRemoteFS.Open(path)
	if err != nil {
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{iotest.HalfReader(r), r}, nil
}

func TestRemotePreviewHandlesShortReadsAndWideCharacters(t *testing.T) {
	text := strings.Repeat("x", 4095)
	fs := &splitPreviewFS{fakeRemoteFS: newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/wide":   fakeRemoteFile(text + "文件"),
		"/long":   fakeRemoteFile(text + "A" + "more"),
		"/binary": fakeRemoteFile("a\x00b"),
	})}
	client := NewClient(fs)
	defer client.Close()
	for path, want := range map[string]string{"/wide": text, "/long": text + "A"} {
		got, err := client.Preview(t.Context(), path)
		if err != nil || got != want {
			t.Errorf("%s: got %d bytes, want %d: %v", path, len(got), len(want), err)
		}
	}
	if got, err := client.Preview(t.Context(), "/binary"); err != nil || !strings.HasPrefix(got, "[binary] ") {
		t.Errorf("missing binary description %q: %v", got, err)
	}
}

func TestPreviewRejectsSpecialFilesBeforeOpen(t *testing.T) {
	fs := &splitPreviewFS{fakeRemoteFS: newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/link": fakeRemoteSymlink(),
		"/pipe": {info: remoteTestInfo{mode: os.ModeNamedPipe}},
		"/dir":  fakeRemoteDir(),
	})}
	client := NewClient(fs)
	defer client.Close()
	for _, path := range []string{"/link", "/pipe", "/dir"} {
		if _, err := client.Preview(t.Context(), path); err == nil {
			t.Errorf("accepted special entry %q", path)
		}
	}
	if fs.opened != 0 {
		t.Fatalf("opened %d special files", fs.opened)
	}
}

func TestReadPreviewBytesLimitsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 8192)), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := PreviewLocal(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 4096 {
		t.Fatalf("preview length = %d, want 4096", len(data))
	}
}

func TestLocalListingKeepsModeAndPermissions(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "file")
	if err := os.WriteFile(name, []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(name)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := ReadLocalDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Mode != info.Mode() {
		t.Fatalf("entries=%v error=%v, want mode %s", entries, err, info.Mode())
	}
}

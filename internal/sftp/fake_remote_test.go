package sftp

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"testing"
	"time"
)

type fakeRemoteFS struct {
	entries      map[string]fakeRemoteEntry
	closed       int
	posixRename  bool
	chmodErr     error
	lstatCalls   int
	readDirCalls int
}

type fakeRemoteEntry struct {
	info remoteTestInfo
	data []byte
}

type remoteTestInfo struct {
	name    string
	size    int64
	mode    fs.FileMode
	modTime time.Time
	dir     bool
}

func (i remoteTestInfo) Name() string       { return i.name }
func (i remoteTestInfo) Size() int64        { return i.size }
func (i remoteTestInfo) Mode() fs.FileMode  { return i.mode }
func (i remoteTestInfo) ModTime() time.Time { return i.modTime }
func (i remoteTestInfo) IsDir() bool        { return i.dir }
func (i remoteTestInfo) Sys() interface{}   { return nil }

func newFakeRemoteFS(entries map[string]fakeRemoteEntry) *fakeRemoteFS {
	fs := &fakeRemoteFS{entries: make(map[string]fakeRemoteEntry), posixRename: true}
	for remotePath, entry := range entries {
		clean := cleanFakeRemotePath(remotePath)
		if entry.info.name == "" {
			entry.info.name = path.Base(clean)
		}
		fs.entries[clean] = entry
	}
	return fs
}

func fakeRemoteDir() fakeRemoteEntry {
	return fakeRemoteEntry{info: remoteTestInfo{mode: os.ModeDir | 0755, dir: true}}
}

func fakeRemoteFile(content string) fakeRemoteEntry {
	return fakeRemoteEntry{
		info: remoteTestInfo{size: int64(len(content)), mode: 0644},
		data: []byte(content),
	}
}

func fakeRemoteSymlink() fakeRemoteEntry {
	return fakeRemoteEntry{info: remoteTestInfo{mode: os.ModeSymlink}}
}

func (f *fakeRemoteFS) Getwd() (string, error) { return "/", nil }

func (f *fakeRemoteFS) Close() error {
	f.closed++
	return nil
}

func (f *fakeRemoteFS) Rename(oldPath, newPath string) error {
	oldPath = cleanFakeRemotePath(oldPath)
	newPath = cleanFakeRemotePath(newPath)
	entry, ok := f.entries[oldPath]
	if !ok {
		return fakePathError("rename", oldPath, os.ErrNotExist)
	}
	delete(f.entries, oldPath)
	entry.info.name = path.Base(newPath)
	f.entries[newPath] = entry
	return nil
}

func (f *fakeRemoteFS) PosixRename(oldPath, newPath string) error {
	return f.Rename(oldPath, newPath)
}

func (f *fakeRemoteFS) HasExtension(name string) (string, bool) {
	return "1", f.posixRename && name == "posix-rename@openssh.com"
}

func (f *fakeRemoteFS) Remove(remotePath string) error {
	remotePath = cleanFakeRemotePath(remotePath)
	if _, ok := f.entries[remotePath]; !ok {
		return fakePathError("remove", remotePath, os.ErrNotExist)
	}
	delete(f.entries, remotePath)
	return nil
}

func (f *fakeRemoteFS) Open(remotePath string) (io.ReadCloser, error) {
	remotePath = cleanFakeRemotePath(remotePath)
	entry, ok := f.entries[remotePath]
	if !ok || entry.info.IsDir() {
		return nil, fakePathError("open", remotePath, os.ErrNotExist)
	}
	return io.NopCloser(bytes.NewReader(entry.data)), nil
}

func (f *fakeRemoteFS) CreateExclusive(remotePath string) (UploadFile, error) {
	remotePath = cleanFakeRemotePath(remotePath)
	if len(path.Base(remotePath)) > 255 {
		return nil, fakePathError("create", remotePath, os.ErrInvalid)
	}
	if _, exists := f.entries[remotePath]; exists {
		return nil, fakePathError("create", remotePath, os.ErrExist)
	}
	return &fakeRemoteWriter{fs: f, path: remotePath, mode: 0644}, nil
}

func (f *fakeRemoteFS) MkdirAll(remotePath string) error {
	remotePath = cleanFakeRemotePath(remotePath)
	if remotePath == "/" {
		f.entries["/"] = fakeRemoteDir()
		return nil
	}
	current := "/"
	for _, part := range strings.Split(strings.Trim(remotePath, "/"), "/") {
		current = JoinRemotePath(current, part)
		entry := fakeRemoteDir()
		entry.info.name = path.Base(current)
		f.entries[current] = entry
	}
	return nil
}

func (f *fakeRemoteFS) Lstat(remotePath string) (os.FileInfo, error) {
	f.lstatCalls++
	remotePath = cleanFakeRemotePath(remotePath)
	entry, ok := f.entries[remotePath]
	if !ok {
		return nil, fakePathError("lstat", remotePath, os.ErrNotExist)
	}
	return entry.info, nil
}

func (f *fakeRemoteFS) ReadDirContext(ctx context.Context, remotePath string) ([]os.FileInfo, error) {
	f.readDirCalls++
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	remotePath = cleanFakeRemotePath(remotePath)
	entry, ok := f.entries[remotePath]
	if !ok || !entry.info.IsDir() {
		return nil, fakePathError("readdir", remotePath, os.ErrNotExist)
	}
	var infos []os.FileInfo
	for candidatePath, candidate := range f.entries {
		if candidatePath == remotePath {
			continue
		}
		if path.Dir(candidatePath) == remotePath {
			infos = append(infos, candidate.info)
		}
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Name() < infos[j].Name()
	})
	return infos, nil
}

type fakeRemoteWriter struct {
	bytes.Buffer
	fs   *fakeRemoteFS
	path string
	mode os.FileMode
}

func (w *fakeRemoteWriter) Stat() (os.FileInfo, error) {
	return remoteTestInfo{name: path.Base(w.path), mode: w.mode}, nil
}

func (w *fakeRemoteWriter) Chmod(mode os.FileMode) error {
	if w.fs.chmodErr != nil {
		return w.fs.chmodErr
	}
	w.mode = mode
	return nil
}

func (w *fakeRemoteWriter) Close() error {
	data := append([]byte(nil), w.Bytes()...)
	w.fs.entries[w.path] = fakeRemoteEntry{
		info: remoteTestInfo{name: path.Base(w.path), size: int64(len(data)), mode: w.mode},
		data: data,
	}
	return nil
}

func cleanFakeRemotePath(remotePath string) string {
	if remotePath == "" {
		return "/"
	}
	clean := path.Clean(remotePath)
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	return clean
}

func fakePathError(op, remotePath string, err error) error {
	return &os.PathError{Op: op, Path: remotePath, Err: err}
}

func assertRemoteContent(t *testing.T, remote *fakeRemoteFS, remotePath, want string) {
	t.Helper()

	entry, exists := remote.entries[cleanFakeRemotePath(remotePath)]
	if !exists {
		t.Fatalf("remote path %s does not exist", remotePath)
	}
	if string(entry.data) != want {
		t.Fatalf("remote content for %s = %q, want %q", remotePath, string(entry.data), want)
	}
}

func assertFileContent(t *testing.T, localPath, want string) {
	t.Helper()

	data, err := os.ReadFile(localPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("local content for %s = %q, want %q", localPath, string(data), want)
	}
}

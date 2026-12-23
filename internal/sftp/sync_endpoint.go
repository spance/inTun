package sftp

import (
	"context"
	"io"
	"os"
	"path"
	"path/filepath"
)

type syncEndpoint interface {
	Lstat(string) (os.FileInfo, error)
	Open(string) (io.ReadCloser, error)
	MkdirAll(string) error
	names(context.Context, string) ([]string, error)
	join(string, string) string
	parent(string) string
	stage(string, bool) (stagedFile, error)
}

type localSide struct{}
type remoteSide struct{ RemoteFS }

func syncEndpoints(remote RemoteFS, direction SyncDirection) (src, dst syncEndpoint) {
	if direction == SyncDownload {
		return remoteSide{remote}, localSide{}
	}
	return localSide{}, remoteSide{remote}
}

func (localSide) Lstat(name string) (os.FileInfo, error)  { return os.Lstat(name) }
func (localSide) Open(name string) (io.ReadCloser, error) { return os.Open(name) }
func (localSide) MkdirAll(name string) error              { return os.MkdirAll(name, 0755) }
func (localSide) join(dir, name string) string            { return filepath.Join(dir, name) }
func (remoteSide) join(dir, name string) string           { return path.Join(dir, name) }

func (localSide) parent(name string) string  { return filepath.Dir(name) }
func (remoteSide) parent(name string) string { return path.Dir(name) }

func (localSide) names(_ context.Context, dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names, nil
}

func (r remoteSide) names(ctx context.Context, dir string) ([]string, error) {
	entries, err := r.ReadDirContext(ctx, dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names, nil
}

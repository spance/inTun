package sftp

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"time"
)

type fileSource interface {
	Lstat(string) (os.FileInfo, error)
	Open(string) (io.ReadCloser, error)
}

// Change permissions on the opened handle, never by resolving its name again.
type UploadFile interface {
	io.WriteCloser
	Stat() (os.FileInfo, error)
	Chmod(os.FileMode) error
}

type RemoteFS interface {
	fileSource
	io.Closer
	Getwd() (string, error)
	Rename(oldPath, newPath string) error
	CreateExclusive(path string) (UploadFile, error)
	Remove(path string) error
	MkdirAll(path string) error
	ReadDirContext(ctx context.Context, path string) ([]os.FileInfo, error)
	PosixRename(oldPath, newPath string) error
	HasExtension(name string) (string, bool)
}

var ErrClientClosed = errors.New("SFTP client is closed")

type Client struct {
	client    RemoteFS
	op        chan struct{}
	closeOnce sync.Once
	closing   chan struct{}
	closeDone chan struct{}
	closeErr  error
}

func NewClient(fs RemoteFS) *Client {
	return &Client{
		client:    fs,
		op:        make(chan struct{}, 1),
		closing:   make(chan struct{}),
		closeDone: make(chan struct{}),
	}
}

func (s *Client) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return s.CloseContext(ctx)
}

func (s *Client) CloseContext(ctx context.Context) error {
	if s == nil || s.client == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		// Reject waiters immediately even when the driver itself is stuck.
		close(s.closing)
		go func() {
			s.closeErr = s.client.Close()
			close(s.closeDone)
		}()
	})
	select {
	case <-s.closeDone:
		return s.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Client) Rename(ctx context.Context, oldPath, newPath string) error {
	fs, done, err := s.beginOperation(ctx)
	if err != nil {
		return err
	}
	defer done()
	if _, err := checkDestination(fs.Lstat, newPath, false); err != nil {
		return err
	}
	if err := checkCanceled(ctx); err != nil {
		return err
	}
	return fs.Rename(oldPath, newPath)
}

func (s *Client) beginOperation(ctx context.Context) (RemoteFS, func(), error) {
	if err := checkCanceled(ctx); err != nil {
		return nil, nil, err
	}
	if s == nil || s.client == nil {
		return nil, nil, ErrClientClosed
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case s.op <- struct{}{}:
	case <-s.closing:
		return nil, nil, ErrClientClosed
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	// The slot, cancellation and close signal can all become ready together.
	release := func() { <-s.op }
	select {
	case <-s.closing:
		release()
		return nil, nil, ErrClientClosed
	case <-ctx.Done():
		release()
		return nil, nil, ctx.Err()
	default:
		return s.client, release, nil
	}
}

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

// RemoteFS is one remote subsystem. Rename must not replace a destination;
// PosixRename is reserved for approved replacements. Close must interrupt pending
// I/O.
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

// ErrClientClosed indicates shutdown has begun, even if the driver is still closing.
var ErrClientClosed = errors.New("SFTP client is closed")

// Client serializes operations on one RemoteFS. Waiting operations are cancellable.
type Client struct {
	client    RemoteFS
	op        chan struct{}
	closeOnce sync.Once
	closing   chan struct{}
	closeDone chan struct{}
	closeErr  error
}

// NewClient takes ownership of fs. Close it even if the first operation fails.
func NewClient(fs RemoteFS) *Client {
	return &Client{
		client:    fs,
		op:        make(chan struct{}, 1),
		closing:   make(chan struct{}),
		closeDone: make(chan struct{}),
	}
}

// Close starts shutdown and waits up to two seconds for the driver.
func (s *Client) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return s.CloseContext(ctx)
}

// CloseContext rejects queued callers before closing the driver once. A deadline
// limits waiting, not the underlying shutdown.
func (s *Client) CloseContext(ctx context.Context) error {
	return s.close(ctx, 0)
}

// CloseAfterCancel rejects queued work immediately but lets a cancelled
// transfer remove its staged file before closing the remote subsystem.
// A stalled operation must not keep the session alive indefinitely.
func (s *Client) CloseAfterCancel() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return s.close(ctx, 1500*time.Millisecond)
}

func (s *Client) close(ctx context.Context, grace time.Duration) error {
	if s == nil || s.client == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		// Reject waiters immediately even when the driver itself is stuck.
		close(s.closing)
		go func() {
			if grace > 0 {
				// Execute owns the operation slot until all deferred cleanup
				// (including remote Remove) has finished.
				select {
				case s.op <- struct{}{}:
					<-s.op
				case <-time.After(grace):
				}
			}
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

// Rename checks the destination and delegates a no-replace rename to the server.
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

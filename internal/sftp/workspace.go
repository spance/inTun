package sftp

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// Provider opens independently owned subsystems on an existing connection.
type Provider interface {
	NewSFTPClient() (RemoteFS, error)
}

// Workspace transfers the initialized client and both initial directory listings to
// the browser.
type Workspace struct {
	Client                  *Client
	LocalDir, RemoteDir     string
	LocalFiles, RemoteFiles []FileEntry
}

// OpenWorkspace takes ownership of remote, including on cancellation or initialization failure.
func OpenWorkspace(ctx context.Context, remote RemoteFS) (Workspace, error) {
	if remote == nil {
		return Workspace{}, errors.New("SFTP client is unavailable")
	}
	client := NewClient(remote)
	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	w, err := client.loadWorkspace(ctx, remote)
	stop()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = client.Close()
		return Workspace{}, err
	}
	return w, nil
}

func (s *Client) loadWorkspace(ctx context.Context, remote RemoteFS) (Workspace, error) {
	w := Workspace{Client: s}
	if err := ctx.Err(); err != nil {
		return w, err
	}
	var err error
	if w.LocalDir, err = os.Getwd(); err != nil {
		return w, fmt.Errorf("local working directory: %w", err)
	}
	if w.RemoteDir, err = remote.Getwd(); err != nil {
		return w, fmt.Errorf("remote working directory: %w", err)
	}
	if w.RemoteDir == "" {
		w.RemoteDir = "/"
	}
	if w.LocalFiles, err = ReadLocalDir(w.LocalDir); err != nil {
		return w, fmt.Errorf("read local directory: %w", err)
	}
	if w.RemoteFiles, err = s.ReadRemoteDir(ctx, w.RemoteDir); err != nil {
		return w, fmt.Errorf("read remote directory: %w", err)
	}
	return w, nil
}

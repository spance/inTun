package sftp

import (
	"context"
	"errors"
	"testing"
	"time"
)

type slowCloseRemote struct {
	*fakeRemoteFS
	started chan struct{}
	release chan struct{}
}

func (f *slowCloseRemote) Close() error {
	close(f.started)
	<-f.release
	return f.fakeRemoteFS.Close()
}

func TestClosingClientUnblocksWaitersBeforeDriverReturns(t *testing.T) {
	fs := &slowCloseRemote{newFakeRemoteFS(nil), make(chan struct{}), make(chan struct{})}
	client := NewClient(fs)
	_, finish, err := client.beginOperation(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer finish()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	queued := make(chan error, 1)
	go func() {
		_, err := client.ReadRemoteDir(ctx, "/")
		queued <- err
	}()
	closed := make(chan error, 1)
	go func() { closed <- client.CloseContext(ctx) }()
	select {
	case <-fs.started:
	case <-ctx.Done():
		close(fs.release)
		t.Fatal("driver close never started")
	}
	err = <-queued
	close(fs.release)
	if !errors.Is(err, ErrClientClosed) {
		t.Fatalf("waiting for operation slot instead of rejecting a closed client: %v", err)
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil || fs.closed != 1 || fs.readDirCalls != 0 {
		t.Fatalf("close error=%v closes=%d reads=%d", err, fs.closed, fs.readDirCalls)
	}
}

func TestClosedClientRejectsAvailableOperationSlot(t *testing.T) {
	fs := newFakeRemoteFS(nil)
	client := NewClient(fs)
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ReadRemoteDir(t.Context(), "/"); !errors.Is(err, ErrClientClosed) || fs.readDirCalls != 0 {
		t.Fatalf("read after close: %v, calls=%d", err, fs.readDirCalls)
	}
}

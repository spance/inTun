package sftp

import (
	"context"
	"errors"
	"testing"
)

func TestWorkspaceOwnsRemote(t *testing.T) {
	fs := newFakeRemoteFS(map[string]fakeRemoteEntry{
		"/": fakeRemoteDir(), "/hello": fakeRemoteFile("world"),
	})
	w, err := OpenWorkspace(t.Context(), fs)
	if err != nil {
		t.Fatal(err)
	}
	if w.LocalDir == "" || w.RemoteDir != "/" || len(w.RemoteFiles) != 1 || w.RemoteFiles[0].Name != "hello" {
		t.Fatalf("unexpected workspace: %+v", w)
	}
	if err := w.Client.Close(); err != nil || fs.closed != 1 {
		t.Fatalf("close count=%d error=%v", fs.closed, err)
	}
}

func TestWorkspaceClosesOnFailure(t *testing.T) {
	for _, cancelFirst := range []bool{true, false} {
		fs := newFakeRemoteFS(nil)
		ctx, cancel := context.WithCancel(t.Context())
		if cancelFirst {
			cancel()
		}
		w, err := OpenWorkspace(ctx, fs)
		cancel()
		if err == nil || (cancelFirst && !errors.Is(err, context.Canceled)) || w.Client != nil || fs.closed != 1 {
			t.Fatalf("cancelled=%v: err=%v client=%v closes=%d", cancelFirst, err, w.Client, fs.closed)
		}
	}
}

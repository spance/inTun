package tunnel

import (
	"context"
	"errors"
	"testing"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/testutil"
)

func TestTunnelOwnsProfile(t *testing.T) {
	m := newTestManager(testutil.NewMockExecutor())
	defer m.StopAll()
	cfg := &session.SSHConfig{
		Host: "example.com", IdentityFiles: []string{"original"},
		ProxyJumps: []session.SSHConfig{{Host: "jump", IdentityFiles: []string{"jump-key"}}},
	}
	tun, err := m.Create("test", cfg, session.Local, "8080", "80")
	if err != nil {
		t.Fatal(err)
	}
	snapshot := m.List()[0]
	snapshot.Endpoint.Host = "other"
	if next := tun.Snapshot().Endpoint; next.Host != cfg.Host {
		t.Fatalf("snapshot changed the endpoint: %+v", next)
	}
	for name, external := range map[string]*session.SSHConfig{
		"input": cfg, "accessor": tun.SSHConfig(),
	} {
		external.IdentityFiles[0] = name
		external.ProxyJumps[0].IdentityFiles[0] = name
		external.ProxyJumps[0].Host = name
		got := tun.SSHConfig()
		if got.IdentityFiles[0] != "original" || got.ProxyJumps[0].IdentityFiles[0] != "jump-key" || got.ProxyJumps[0].Host != "jump" {
			t.Fatalf("%s can modify the runtime profile", name)
		}
	}
}

type openingConnection struct {
	*testutil.MockConnection
	open func() sftp.RemoteFS
}

func (c *openingConnection) NewSFTPClient() (sftp.RemoteFS, error) {
	return c.open(), nil
}

type staleRemote struct {
	sftp.RemoteFS
	closed bool
}

func (r *staleRemote) Close() error {
	r.closed = true
	return nil
}

func TestOpeningSFTPRejectsReplacedRunWithSameID(t *testing.T) {
	m := newTestManager(testutil.NewMockExecutor())
	defer m.StopAll()
	stale := &staleRemote{}
	first := &openingConnection{MockConnection: testutil.NewMockConnection(), open: func() sftp.RemoteFS {
		if err := m.Restart(1); err != nil {
			t.Fatal(err)
		}
		return stale
	}}
	m.tunnels = []*Tunnel{{id: 1, status: StatusRunning, conn: first, hasSSHConfig: true, sshConfig: session.SSHConfig{Host: "example.com"}}}
	fs, err := m.GetSFTPClient(1)
	if !errors.Is(err, context.Canceled) || fs != nil || !stale.closed {
		t.Fatalf("old SFTP client returned after restart: fs=%v closed=%t err=%v", fs, stale.closed, err)
	}
	if got, ok := m.Get(1); !ok || got.Status != StatusRunning {
		t.Fatal("discarding the stale client stopped the new run")
	}
}

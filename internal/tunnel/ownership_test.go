package tunnel

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/testutil"
)

type testSFTPConnection struct {
	*testutil.MockConnection
	client sftp.RemoteFS
	err    error
}

func (c *testSFTPConnection) NewSFTPClient() (sftp.RemoteFS, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.client, nil
}

func TestManagerGetSFTPClient(t *testing.T) {
	wantClient := &struct{ sftp.RemoteFS }{}
	conn := &testSFTPConnection{MockConnection: testutil.NewMockConnection(), client: wantClient}
	m := newTestManager(testutil.NewMockExecutor())
	m.tunnels = append(m.tunnels, &Tunnel{id: 1, status: StatusRunning, conn: conn})

	got, err := m.GetSFTPClient(1)
	if err != nil {
		t.Fatal(err)
	}
	if got != wantClient {
		t.Fatalf("GetSFTPClient = %#v, want %#v", got, wantClient)
	}
}

func TestManagerGetSFTPClientRejectsInvalidStates(t *testing.T) {
	m := newTestManager(testutil.NewMockExecutor())
	m.tunnels = append(m.tunnels,
		&Tunnel{id: 1, status: StatusStopped, conn: &testSFTPConnection{MockConnection: testutil.NewMockConnection()}},
		&Tunnel{id: 2, status: StatusRunning, conn: testutil.NewMockConnection()},
		&Tunnel{id: 3, status: StatusRunning, conn: &testSFTPConnection{MockConnection: testutil.NewMockConnection(), err: fmt.Errorf("sftp failed")}},
	)

	tests := []struct {
		id   int
		want string
	}{
		{id: 1, want: "is not running"},
		{id: 2, want: "does not support SFTP"},
		{id: 3, want: "sftp failed"},
		{id: 99, want: "not found"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("id-%d", tt.id), func(t *testing.T) {
			_, err := m.GetSFTPClient(tt.id)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("GetSFTPClient(%d) error = %v, want containing %q", tt.id, err, tt.want)
			}
		})
	}
}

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

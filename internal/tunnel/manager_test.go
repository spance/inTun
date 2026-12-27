package tunnel

import (
	"strings"
	"testing"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func localMapping(name string, profile *session.SSHConfig) CreateRequest {
	return CreateRequest{
		Name: name, Profile: profile,
		Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"},
	}
}

func TestManagerCreate(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)

	cfg := &session.SSHConfig{
		Host: "example.com",
		Port: "22",
		User: "testuser",
	}

	tunnel, err := m.Create(localMapping("test-tunnel", cfg))
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	snapshot := tunnel.Snapshot()
	if snapshot.ID != 1 {
		t.Errorf("tunnel.ID = %d, want 1", snapshot.ID)
	}
	if snapshot.Name != "test-tunnel" {
		t.Errorf("tunnel.Name = %q, want %q", snapshot.Name, "test-tunnel")
	}
	if snapshot.Status != StatusRunning {
		t.Errorf("tunnel.Status = %v, want %v", snapshot.Status, StatusRunning)
	}
	if mockExec.GetCallCount() != 1 {
		t.Errorf("Connect called %d times, want 1", mockExec.GetCallCount())
	}
}

func TestManagerCreateError(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	mockExec.ConnectErr = testutil.ErrConnectFailed
	m := newTestManager(mockExec)

	cfg := &session.SSHConfig{Host: "example.com"}

	tunnel, err := m.Create(localMapping("test", cfg))
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	snapshot := tunnel.Snapshot()
	if snapshot.Status != StatusError {
		t.Errorf("tunnel.Status = %v, want %v", snapshot.Status, StatusError)
	}
	if snapshot.Error == "" {
		t.Error("tunnel.Error is empty")
	}
}

func TestManagerCreateKeepsAsyncConnectionConnectingUntilReady(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetRunning(false)
	mockExec := testutil.NewMockExecutor()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return conn, nil
	}
	m := newTestManager(mockExec)

	tun, err := m.Create(localMapping("slow", &session.SSHConfig{Host: "example.com"}))
	if err != nil {
		t.Fatalf("Create returned error for in-progress connection: %v", err)
	}
	if tun.Snapshot().Status != StatusConnecting {
		t.Fatalf("initial status = %v, want Connecting", tun.Snapshot().Status)
	}

	conn.SetRunning(true)

	if tun.Snapshot().Status != StatusRunning {
		t.Fatalf("ready status = %v, want Running", tun.Snapshot().Status)
	}
}

func TestManagerCreatePassesForwardSpec(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	var captured session.ForwardSpec
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		captured = spec
		return testutil.NewMockConnection(), nil
	}
	m := newTestManager(mockExec)
	tun, err := m.Create(CreateRequest{
		Name: "udp", Profile: &session.SSHConfig{Host: "example.com"},
		Forward: session.ForwardSpec{Type: session.Local, Protocol: session.UDP, LocalAddr: "127.0.0.1:5353", RemoteAddr: "127.0.0.1:53"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if tun.ForwardSpec().Protocol != session.UDP || captured.Type != session.Local || captured.Protocol != session.UDP || captured.LocalAddr != "127.0.0.1:5353" || captured.RemoteAddr != "127.0.0.1:53" {
		t.Fatalf("captured forward = %#v, tunnel protocol = %s", captured, tun.ForwardSpec().Protocol)
	}
}

func TestManagerCreateAsyncConnectionFailureBecomesError(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetRunning(false)
	mockExec := testutil.NewMockExecutor()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return conn, nil
	}
	m := newTestManager(mockExec)

	tun, err := m.Create(localMapping("slow-fail", &session.SSHConfig{Host: "example.com"}))
	if err != nil {
		t.Fatalf("Create returned error for in-progress connection: %v", err)
	}

	conn.SetFailure(session.FailureSSHConnection, "timeout")

	if tun.Snapshot().Status != StatusError {
		t.Fatalf("failed status = %v, want Error", tun.Snapshot().Status)
	}
	if !strings.Contains(tun.Snapshot().Error, "timeout") {
		t.Fatalf("error = %q, want timeout", tun.Snapshot().Error)
	}
}

func TestManagerList(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)

	cfg := &session.SSHConfig{Host: "host1"}
	if _, err := m.Create(localMapping("t1", cfg)); err != nil {
		t.Fatal(err)
	}

	cfg2 := &session.SSHConfig{Host: "host2"}
	if _, err := m.Create(CreateRequest{Name: "t2", Profile: cfg2, Forward: session.ForwardSpec{Type: session.Remote, LocalAddr: "9090", RemoteAddr: "90"}}); err != nil {
		t.Fatal(err)
	}

	list := m.List()
	if len(list) != 2 {
		t.Errorf("List returned %d tunnels, want 2", len(list))
	}
}

func TestManagerStop(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)

	cfg := &session.SSHConfig{Host: "example.com"}
	tunnel, err := m.Create(localMapping("test", cfg))
	if err != nil {
		t.Fatal(err)
	}

	if err := m.Stop(tunnel.ID()); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if tunnel.Snapshot().Status != StatusStopped {
		t.Errorf("tunnel.Status = %v, want %v", tunnel.Snapshot().Status, StatusStopped)
	}
}

func TestManagerStopNotFound(t *testing.T) {
	m := NewManager(Dependencies{})

	err := m.Stop(999)
	if err == nil {
		t.Fatal("expected error for non-existent tunnel")
	}
}

func TestManagerDelete(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)

	cfg := &session.SSHConfig{Host: "example.com"}
	tunnel, err := m.Create(localMapping("test", cfg))
	if err != nil {
		t.Fatal(err)
	}

	if err := m.Delete(tunnel.ID()); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if len(m.List()) != 0 {
		t.Errorf("List returned %d tunnels after delete, want 0", len(m.List()))
	}
}

func TestManagerRestart(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)

	cfg := &session.SSHConfig{Host: "example.com"}
	tunnel, err := m.Create(localMapping("test", cfg))
	if err != nil {
		t.Fatal(err)
	}

	if err := m.Stop(tunnel.ID()); err != nil {
		t.Fatal(err)
	}

	if err := m.Restart(tunnel.ID()); err != nil {
		t.Fatalf("Restart failed: %v", err)
	}

	if tunnel.Snapshot().Status != StatusRunning {
		t.Errorf("tunnel.Status = %v after restart, want %v", tunnel.Snapshot().Status, StatusRunning)
	}

	if mockExec.GetCallCount() != 2 {
		t.Errorf("Connect called %d times, want 2 (create + restart)", mockExec.GetCallCount())
	}
}

func TestManagerGetReturnsMatchingTunnel(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)
	cfg := &session.SSHConfig{Host: "example.com"}

	first, err := m.Create(localMapping("first", cfg))
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.Create(CreateRequest{Name: "second", Profile: cfg, Forward: session.ForwardSpec{Type: session.Remote, LocalAddr: "9090", RemoteAddr: "90"}})
	if err != nil {
		t.Fatal(err)
	}

	if got, ok := m.Get(second.ID()); !ok || got.ID != second.ID() {
		t.Fatalf("Get(%d) = %#v, want second tunnel", second.ID(), got)
	}
	if got, ok := m.Get(first.ID()); !ok || got.ID != first.ID() {
		t.Fatalf("Get(%d) = %#v, want first tunnel", first.ID(), got)
	}
	if got, ok := m.Get(999); ok {
		t.Fatalf("Get missing tunnel = %#v, want nil", got)
	}
}

func TestManagerUsesInjectedExecutor(t *testing.T) {
	authCtx := &session.AuthContext{}
	mockExec := testutil.NewMockExecutor()
	m := NewManager(Dependencies{Executor: mockExec, Auth: authCtx})

	cfg := &session.SSHConfig{Host: "example.com"}
	if _, err := m.Create(localMapping("test", cfg)); err != nil {
		t.Fatal(err)
	}
	if mockExec.GetCallCount() != 1 {
		t.Fatalf("custom executor call count = %d, want 1", mockExec.GetCallCount())
	}
}

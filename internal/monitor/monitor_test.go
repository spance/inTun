package monitor

import (
	"context"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
	"github.com/spance/intun/internal/tunnel"
)

func TestNewMonitor(t *testing.T) {
	m := tunnel.NewManager(tunnel.Dependencies{})
	mon := NewMonitor(m, 1*time.Second)

	if mon.manager == nil {
		t.Error("manager should be set")
	}
	if mon.interval != 1*time.Second {
		t.Errorf("interval = %v, want 1s", mon.interval)
	}
	if mon.ctx == nil {
		t.Error("ctx should be initialized")
	}
}

func TestMonitorDefaultsInvalidIntervalAndStartsOnce(t *testing.T) {
	mon := NewMonitor(tunnel.NewManager(tunnel.Dependencies{}), 0)
	if mon.interval != defaultMonitorInterval {
		t.Fatalf("interval = %v, want %v", mon.interval, defaultMonitorInterval)
	}
	mon.Start()
	mon.Start()
	mon.Stop()
	mon.Stop()
}

func TestMonitorStartStop(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	mon := NewMonitor(m, 100*time.Millisecond)
	mon.Start()

	time.Sleep(250 * time.Millisecond)

	mon.Stop()

	if mon.ctx.Err() == nil {
		t.Error("context should be cancelled after Stop")
	}
}

func TestMonitorUpdatesStats(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	mockConn := testutil.NewMockConnection()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return mockConn, nil
	}

	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.Create("test", cfg, session.Local, "8080", "80")

	mockConn.SetStats(1024, 2048)

	mon := NewMonitor(m, 50*time.Millisecond)
	mon.Start()

	time.Sleep(150 * time.Millisecond)

	mon.Stop()

	snapshot := tun.Snapshot()
	if snapshot.UploadBytes != 1024 {
		t.Errorf("UploadBytes = %d, want 1024", snapshot.UploadBytes)
	}
	if snapshot.DownloadBytes != 2048 {
		t.Errorf("DownloadBytes = %d, want 2048", snapshot.DownloadBytes)
	}
}

func TestMonitorDetectsConnectionFailure(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	mockConn := testutil.NewMockConnection()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return mockConn, nil
	}

	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.Create("test", cfg, session.Local, "8080", "80")

	mon := NewMonitor(m, 20*time.Millisecond)
	mon.Start()

	time.Sleep(60 * time.Millisecond)

	if tun.Snapshot().Status != tunnel.StatusRunning {
		t.Errorf("Status should remain Running when connection is healthy")
	}

	mockConn.SetError("SSH_KEEPALIVE_FAILED: connection reset")

	time.Sleep(60 * time.Millisecond)

	mon.Stop()

	if tun.Snapshot().Status != tunnel.StatusError {
		t.Errorf("Status = %v after connection failure, want Error", tun.Snapshot().Status)
	}
}

func TestMonitorSuccessfulPing(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	mockConn := testutil.NewMockConnection()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return mockConn, nil
	}

	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.Create("test", cfg, session.Local, "8080", "80")

	mockConn.SetPing(50 * time.Millisecond)

	mon := NewMonitor(m, 20*time.Millisecond)
	mon.Start()

	time.Sleep(200 * time.Millisecond)

	mon.Stop()

	if tun.Snapshot().Status != tunnel.StatusRunning {
		t.Errorf("Status = %v, want Running", tun.Snapshot().Status)
	}
	if tun.Snapshot().Latency == 0 {
		t.Error("Latency should be updated from ping")
	}
}

func TestMonitorSkipsStoppedTunnels(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.Create("test", cfg, session.Local, "8080", "80")
	if err := m.Stop(tun.ID()); err != nil {
		t.Fatal(err)
	}

	mon := NewMonitor(m, 50*time.Millisecond)
	mon.Start()

	time.Sleep(100 * time.Millisecond)

	mon.Stop()

	if tun.Snapshot().UploadBytes != 0 {
		t.Error("Stopped tunnel should not update stats")
	}
}

func TestMonitorHandlesConnectionFailure(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	mockConn := testutil.NewMockConnection()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return mockConn, nil
	}

	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.Create("test", cfg, session.Local, "8080", "80")

	mockConn.SetRunning(false)

	mon := NewMonitor(m, 50*time.Millisecond)
	mon.Start()

	time.Sleep(150 * time.Millisecond)

	mon.Stop()

	if tun.Snapshot().Status != tunnel.StatusError {
		t.Errorf("Status = %v, want Error", tun.Snapshot().Status)
	}
}

func TestPingIntervalMultiplier(t *testing.T) {
	if pingIntervalMultiplier != 5 {
		t.Errorf("pingIntervalMultiplier = %d, want 5", pingIntervalMultiplier)
	}
}

func TestMonitorMultipleTunnels(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	conn1 := testutil.NewMockConnection()
	conn2 := testutil.NewMockConnection()
	conn1.SetStats(100, 200)
	conn2.SetStats(300, 400)
	call := 0
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		call++
		if call == 1 {
			return conn1, nil
		}
		return conn2, nil
	}

	tun1, _ := m.Create("t1", cfg, session.Local, "8080", "80")
	tun2, _ := m.Create("t2", cfg, session.Local, "9090", "90")

	mon := NewMonitor(m, 50*time.Millisecond)
	mon.Start()

	time.Sleep(150 * time.Millisecond)

	mon.Stop()

	if got := tun1.Snapshot().UploadBytes; got != 100 {
		t.Errorf("tun1.UploadBytes = %d, want 100", got)
	}
	if got := tun2.Snapshot().UploadBytes; got != 300 {
		t.Errorf("tun2.UploadBytes = %d, want 300", got)
	}
}

func TestMonitorContextCancellation(t *testing.T) {
	m := tunnel.NewManager(tunnel.Dependencies{})

	ctx, cancel := context.WithCancel(context.Background())
	mon := &Monitor{
		manager:  m,
		interval: 10 * time.Millisecond,
		ctx:      ctx,
		cancel:   cancel,
	}

	mon.Start()

	cancel()

	time.Sleep(50 * time.Millisecond)

	mon.wg.Wait()
}

func TestMonitorCalculatesSpeed(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	mockConn := testutil.NewMockConnection()
	mockExec.ConnectFn = func(cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		return mockConn, nil
	}

	m := tunnel.NewManager(tunnel.Dependencies{Executor: mockExec})

	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "user"}
	tun, _ := m.Create("test", cfg, session.Local, "8080", "80")
	mockConn.SetStats(0, 0)

	mon := NewMonitor(m, 100*time.Millisecond)
	mon.Start()

	time.Sleep(120 * time.Millisecond)

	mockConn.SetStats(5000, 10000)

	time.Sleep(150 * time.Millisecond)

	mon.Stop()

	snapshot := tun.Snapshot()
	if snapshot.UploadBytes != 5000 {
		t.Errorf("UploadBytes = %d, want 5000", snapshot.UploadBytes)
	}
	if snapshot.DownloadBytes != 10000 {
		t.Errorf("DownloadBytes = %d, want 10000", snapshot.DownloadBytes)
	}

	if snapshot.UploadSpeed <= 0 && snapshot.UploadBytes > 0 {
		t.Errorf("UploadSpeed should be positive when traffic increased, got %d", snapshot.UploadSpeed)
	}
	if snapshot.DownloadSpeed <= 0 && snapshot.DownloadBytes > 0 {
		t.Errorf("DownloadSpeed should be positive when traffic increased, got %d", snapshot.DownloadSpeed)
	}
}

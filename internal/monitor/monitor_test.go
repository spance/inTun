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

func monitoredTunnel(t *testing.T) (*tunnel.Manager, *tunnel.Tunnel, *testutil.MockConnection) {
	t.Helper()
	exec := testutil.NewMockExecutor()
	manager := tunnel.NewManager(tunnel.Dependencies{Executor: exec})
	t.Cleanup(manager.StopAll)
	tun, err := manager.Create(tunnel.CreateRequest{
		Name: "test", Profile: &session.SSHConfig{Host: "example.com", Port: "22", User: "user"},
		Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return manager, tun, exec.GetLastConnection()
}

func TestMonitorUpdatesStats(t *testing.T) {
	m, tun, mockConn := monitoredTunnel(t)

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
	m, tun, mockConn := monitoredTunnel(t)

	mon := NewMonitor(m, 20*time.Millisecond)
	mon.Start()

	time.Sleep(60 * time.Millisecond)

	if tun.Snapshot().Status != tunnel.StatusRunning {
		t.Errorf("Status should remain Running when connection is healthy")
	}

	mockConn.SetFailure(session.FailureSSHKeepalive, "connection reset")

	time.Sleep(60 * time.Millisecond)

	mon.Stop()

	if tun.Snapshot().Status != tunnel.StatusError {
		t.Errorf("Status = %v after connection failure, want Error", tun.Snapshot().Status)
	}
}

func TestMonitorReadsCachedLatency(t *testing.T) {
	m, tun, mockConn := monitoredTunnel(t)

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
	m, tun, _ := monitoredTunnel(t)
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
	m, tun, mockConn := monitoredTunnel(t)

	mockConn.SetRunning(false)

	mon := NewMonitor(m, 50*time.Millisecond)
	mon.Start()

	time.Sleep(150 * time.Millisecond)

	mon.Stop()

	if tun.Snapshot().Status != tunnel.StatusError {
		t.Errorf("Status = %v, want Error", tun.Snapshot().Status)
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

	tun1, err := m.Create(tunnel.CreateRequest{Name: "t1", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"}})
	if err != nil {
		t.Fatal(err)
	}
	tun2, err := m.Create(tunnel.CreateRequest{Name: "t2", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "9090", RemoteAddr: "90"}})
	if err != nil {
		t.Fatal(err)
	}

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
	m, tun, mockConn := monitoredTunnel(t)
	mockConn.SetStats(0, 0)

	start := time.Now()
	m.Sample(start)
	mockConn.SetStats(5000, 10000)
	m.Sample(start.Add(2 * time.Second))

	snapshot := tun.Snapshot()
	if snapshot.UploadBytes != 5000 {
		t.Errorf("UploadBytes = %d, want 5000", snapshot.UploadBytes)
	}
	if snapshot.DownloadBytes != 10000 {
		t.Errorf("DownloadBytes = %d, want 10000", snapshot.DownloadBytes)
	}

	if snapshot.UploadSpeed != 2500 || snapshot.DownloadSpeed != 5000 {
		t.Fatalf("rates=%d/%d", snapshot.UploadSpeed, snapshot.DownloadSpeed)
	}
}

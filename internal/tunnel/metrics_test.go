package tunnel

import (
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func TestStopAndRestartCaptureFinalConnectionTotals(t *testing.T) {
	mockExec := testutil.NewMockExecutor()
	m := newTestManager(mockExec)
	tun, err := m.Create(localMapping("test", &session.SSHConfig{Host: "example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	first := mockExec.GetLastConnection()
	first.SetStats(100, 200)
	if err := m.Restart(tun.ID()); err != nil {
		t.Fatal(err)
	}
	second := mockExec.GetLastConnection()
	second.SetStats(25, 50)
	m.Sample(time.Now())
	snapshot, ok := m.Get(tun.ID())
	if !ok || snapshot.UploadBytes != 125 || snapshot.DownloadBytes != 250 {
		t.Fatalf("restart totals = %#v, want 125/250", snapshot)
	}
	second.SetStats(40, 80)
	if err := m.Stop(tun.ID()); err != nil {
		t.Fatal(err)
	}
	snapshot, _ = m.Get(tun.ID())
	if snapshot.UploadBytes != 140 || snapshot.DownloadBytes != 280 {
		t.Fatalf("stop totals = %d/%d, want 140/280", snapshot.UploadBytes, snapshot.DownloadBytes)
	}
}

func TestStopCapturesBytesProducedUntilConnectionCloses(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetStats(100, 200)
	conn.OnStop = func() {
		conn.SetStats(125, 250)
	}
	exec := testutil.NewMockExecutor()
	exec.ConnectFn = func(*session.SSHConfig, session.ForwardSpec) (*testutil.MockConnection, error) {
		return conn, nil
	}
	m := newTestManager(exec)
	tun, err := m.Create(localMapping("test", &session.SSHConfig{Host: "example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	m.Sample(time.Now())

	if err := m.Stop(tun.ID()); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := m.Get(tun.ID())
	if snapshot.UploadBytes != 125 || snapshot.DownloadBytes != 250 {
		t.Fatalf("final totals = %d/%d, want 125/250", snapshot.UploadBytes, snapshot.DownloadBytes)
	}
}

func TestSampleAtReadyTime(t *testing.T) {
	now := time.Unix(100, 0)
	conn := testutil.NewMockConnection()
	tun := &Tunnel{status: StatusRunning, conn: conn, lastSample: now}
	conn.SetStats(100, 200)
	conn.SetPing(45 * time.Millisecond)
	tun.refreshStats(now)
	tun.refreshStats(now)
	s := tun.Snapshot()
	if s.UploadBytes != 100 || s.DownloadBytes != 200 || s.Latency != 45*time.Millisecond ||
		s.UploadSpeed != 0 || s.DownloadSpeed != 0 {
		t.Fatalf("instant sample: %+v", s)
	}
	conn.SetStats(300, 400)
	tun.refreshStats(now.Add(2 * time.Second))
	s = tun.Snapshot()
	if s.UploadBytes != 300 || s.DownloadBytes != 400 || s.UploadSpeed != 150 || s.DownloadSpeed != 200 {
		t.Fatalf("first elapsed interval: %+v", s)
	}
}

func TestTunnelUpdateStats(t *testing.T) {
	conn := testutil.NewMockConnection()
	conn.SetStats(1000, 2000)
	tun := &Tunnel{
		id:     1,
		status: StatusRunning,
		conn:   conn,
	}

	conn.SetPing(50 * time.Millisecond)
	tun.lastSample = time.Unix(0, 0)
	tun.refreshStats(tun.lastSample.Add(2 * time.Second))
	snapshot := tun.Snapshot()

	if snapshot.UploadBytes != 1000 {
		t.Errorf("UploadBytes = %d, want 1000", snapshot.UploadBytes)
	}
	if snapshot.DownloadBytes != 2000 {
		t.Errorf("DownloadBytes = %d, want 2000", snapshot.DownloadBytes)
	}
	if snapshot.UploadSpeed != 500 || snapshot.DownloadSpeed != 1000 {
		t.Fatalf("expected elapsed-time rates 500/1000, got %d/%d", snapshot.UploadSpeed, snapshot.DownloadSpeed)
	}
	if snapshot.Latency != 50*time.Millisecond {
		t.Errorf("Latency = %v, want 50ms", snapshot.Latency)
	}
}

func TestTunnelGetSnapshotReturnsAtomicStats(t *testing.T) {
	tun := &Tunnel{upload: trafficMeter{total: 123}, download: trafficMeter{total: 456}}

	got := tun.Snapshot()
	if got.UploadBytes != 123 || got.DownloadBytes != 456 {
		t.Fatalf("GetSnapshot = %#v, want upload 123 download 456", got)
	}
}

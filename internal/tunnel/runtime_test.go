package tunnel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func TestLateFinalCountersDoNotChangeNewRunRate(t *testing.T) {
	exec := testutil.NewMockExecutor()
	m := newTestManager(exec)
	defer m.StopAll()
	tun, err := m.Create("test", &session.SSHConfig{Host: "example.com"}, session.Local, "8080", "80")
	if err != nil {
		t.Fatal(err)
	}
	first := exec.GetLastConnection()
	first.SetStats(10, 20)
	var during Snapshot
	first.OnStop = func() {
		if err := m.Restart(tun.ID()); err != nil {
			t.Fatal(err)
		}
		exec.GetLastConnection().SetStats(5, 7)
		m.Sample(time.Now().Add(time.Second))
		during = tun.Snapshot()
	}
	first.SetFailure(session.FailureSSHConnectionLost, "lost")
	after := tun.Snapshot()
	if after.Status != StatusRunning || after.UploadBytes != 15 || after.DownloadBytes != 27 ||
		after.UploadSpeed != during.UploadSpeed || after.DownloadSpeed != during.DownloadSpeed {
		t.Fatalf("late settlement changed the new run: during=%+v after=%+v", during, after)
	}
}

func TestFailureReleasesRunAndSettlesTrafficExactlyOnce(t *testing.T) {
	exec := testutil.NewMockExecutor()
	m := newTestManager(exec)
	defer m.StopAll()
	tun, err := m.Create("test", &session.SSHConfig{Host: "example.com"}, session.Local, "8080", "80")
	if err != nil {
		t.Fatal(err)
	}
	first := exec.GetLastConnection()
	first.SetStats(10, 20)
	first.SetPing(time.Millisecond)
	m.Sample(time.Now().Add(time.Second))
	first.SetStats(15, 25)
	first.OnStop = func() {
		first.SetStats(16, 27)
	}
	first.SetFailure(session.FailureSSHConnectionLost, "disconnected")
	first.SetFailure(session.FailureSSHConnection, "late failure")
	m.Sample(time.Now().Add(2 * time.Second))
	snapshot := tun.Snapshot()
	if snapshot.UploadBytes != 16 || snapshot.DownloadBytes != 27 ||
		snapshot.UploadSpeed != 0 || snapshot.DownloadSpeed != 0 || snapshot.LatencyKnown ||
		snapshot.Status != StatusError || snapshot.Failure == nil || snapshot.Failure.Detail != "disconnected" {
		t.Fatalf("failure did not settle the last sample: %+v", snapshot)
	}
	if err := m.Restart(tun.ID()); err != nil {
		t.Fatal(err)
	}
	second := exec.GetLastConnection()
	first.SetFailure(session.FailureSSHConnection, "stale run")
	second.SetStats(2, 3)
	m.Sample(time.Now().Add(time.Second))
	if snapshot := tun.Snapshot(); snapshot.Status != StatusRunning || snapshot.UploadBytes != 18 || snapshot.DownloadBytes != 30 {
		t.Fatalf("failure was counted twice or interfered with restart: %+v", snapshot)
	}
}

func TestFinalSampleHandlesIndependentCounterResets(t *testing.T) {
	exec := testutil.NewMockExecutor()
	m := newTestManager(exec)
	tun, err := m.Create("test", &session.SSHConfig{Host: "example.com"}, session.Local, "8080", "80")
	if err != nil {
		t.Fatal(err)
	}
	conn := exec.GetLastConnection()
	now := time.Now()
	conn.SetStats(10, 20)
	m.Sample(now.Add(time.Second))
	conn.SetStats(3, 25)
	m.Sample(now.Add(2 * time.Second))
	conn.SetStats(5, 4)
	if err := m.Stop(tun.ID()); err != nil {
		t.Fatal(err)
	}
	if snapshot := tun.Snapshot(); snapshot.UploadBytes != 15 || snapshot.DownloadBytes != 29 {
		t.Fatalf("final totals = %d/%d, want 15/29", snapshot.UploadBytes, snapshot.DownloadBytes)
	}
}

func TestFailedRunCancelsPromptContextAndReleasesOwnership(t *testing.T) {
	for _, async := range []bool{false, true} {
		var run context.Context
		conn := testutil.NewMockConnection()
		exec := testutil.NewMockExecutor()
		exec.ConnectContextFn = func(auth *session.AuthContext, _ *session.SSHConfig, _ session.ForwardSpec) (*testutil.MockConnection, error) {
			run = auth.Cancel
			if !async {
				return nil, testutil.ErrConnectFailed
			}
			return conn, nil
		}
		m := newTestManager(exec)
		tun, err := m.Create("test", &session.SSHConfig{Host: "example.com"}, session.Local, "8080", "80")
		if async {
			if err != nil {
				t.Fatal(err)
			}
			conn.SetFailure(session.FailureSSHConnectionLost, "lost")
		} else if err == nil {
			t.Fatal("missing connect error")
		}
		if !errors.Is(run.Err(), context.Canceled) || tun.cancel != nil || tun.conn != nil || tun.Snapshot().Status != StatusError {
			t.Errorf("async=%v: failed run retained resources or context", async)
		}
		m.StopAll()
	}
}

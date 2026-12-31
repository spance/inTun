package tunnel

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func TestRestartResetsAttemptTimeButNotCreationTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		manager := newTestManager(testutil.NewMockExecutor())
		defer manager.StopAll()
		tun, err := manager.Create(localMapping("edge", &session.SSHConfig{Host: "example.com"}))
		if err != nil {
			t.Fatal(err)
		}
		before := tun.Snapshot()
		time.Sleep(time.Minute)
		if err := manager.Restart(tun.ID()); err != nil {
			t.Fatal(err)
		}
		after := tun.Snapshot()
		if after.AttemptAt.Sub(before.AttemptAt) != time.Minute || !before.CreatedAt.Equal(after.CreatedAt) {
			t.Fatalf("restart: created %v, attempted %v", after.CreatedAt, after.AttemptAt)
		}
	})
}

func TestDeleteRejectsLateConnectionResult(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	conn := testutil.NewMockConnection()
	exec := testutil.NewMockExecutor()
	exec.ConnectContextFn = func(ctx *session.AuthContext, cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		close(started)
		<-release
		return conn, nil
	}
	m := newTestManager(exec)

	createDone := make(chan error, 1)
	go func() {
		_, err := m.Create(localMapping("late", &session.SSHConfig{Host: "example.com"}))
		createDone <- err
	}()
	<-started
	if err := m.Delete(1); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-createDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("late Create error = %v, want context cancellation", err)
	}
	if len(m.List()) != 0 {
		t.Fatal("deleted tunnel was restored by a late connection")
	}
	if conn.IsRunning() {
		t.Fatal("late connection was not stopped")
	}
}

func TestDeletedTunnelCannotBeStartedThroughStaleReference(t *testing.T) {
	exec := testutil.NewMockExecutor()
	m := newTestManager(exec)
	tun, err := m.Create(localMapping("deleted", &session.SSHConfig{Host: "example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(tun.ID()); err != nil {
		t.Fatal(err)
	}

	if err := m.startTunnel(tun); !errors.Is(err, errTunnelDeleted) {
		t.Fatalf("start deleted tunnel error = %v, want %v", err, errTunnelDeleted)
	}
	if got := exec.GetCallCount(); got != 1 {
		t.Fatalf("Connect called %d times, want only the initial create", got)
	}
}

func TestRestartSupersedesBlockedConnectionGeneration(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstConn := testutil.NewMockConnection()
	secondConn := testutil.NewMockConnection()
	exec := testutil.NewMockExecutor()
	var call atomic.Int32
	exec.ConnectContextFn = func(ctx *session.AuthContext, cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		if call.Add(1) == 1 {
			close(firstStarted)
			<-releaseFirst
			return firstConn, nil
		}
		return secondConn, nil
	}
	m := newTestManager(exec)

	createDone := make(chan error, 1)
	go func() {
		_, err := m.Create(localMapping("restart", &session.SSHConfig{Host: "example.com"}))
		createDone <- err
	}()
	<-firstStarted
	if err := m.Restart(1); err != nil {
		t.Fatal(err)
	}
	close(releaseFirst)
	if err := <-createDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("superseded Create error = %v", err)
	}
	snapshot, ok := m.Get(1)
	if !ok || snapshot.Status != StatusRunning {
		t.Fatalf("restart snapshot = %#v", snapshot)
	}
	if firstConn.IsRunning() {
		t.Fatal("superseded connection was not stopped")
	}
	if !secondConn.IsRunning() {
		t.Fatal("current connection was stopped")
	}
}

func TestStopCancelsInFlightConnectContextAndAuthRequests(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})
	prompts := make(session.Prompts, 1)
	authCtx := &session.AuthContext{Prompt: prompts.Ask}
	exec := testutil.NewMockExecutor()
	exec.ConnectContextFn = func(ctx *session.AuthContext, cfg *session.SSHConfig, spec session.ForwardSpec) (*testutil.MockConnection, error) {
		close(started)
		_, err := ctx.Request(session.AuthRequest{ID: ctx.TunnelID})
		close(cancelled)
		return nil, err
	}
	m := NewManager(Dependencies{Executor: exec, Auth: authCtx})

	createDone := make(chan error, 1)
	go func() {
		_, err := m.Create(localMapping("cancel", &session.SSHConfig{Host: "example.com"}))
		createDone <- err
	}()
	<-started
	req := <-prompts
	if err := m.Stop(1); err != nil {
		t.Fatal(err)
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("connect context was not cancelled")
	}
	<-createDone
	select {
	case <-req.Done:
		if req.ID != 1 {
			t.Fatalf("cancelled auth request id=%d", req.ID)
		}
	default:
		t.Fatal("auth prompt cancellation was not requested")
	}
}

func TestLateFinalCountersDoNotChangeNewRunRate(t *testing.T) {
	exec := testutil.NewMockExecutor()
	m := newTestManager(exec)
	defer m.StopAll()
	tun, err := m.Create(localMapping("test", &session.SSHConfig{Host: "example.com"}))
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
	tun, err := m.Create(localMapping("test", &session.SSHConfig{Host: "example.com"}))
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
	tun, err := m.Create(localMapping("test", &session.SSHConfig{Host: "example.com"}))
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
		tun, err := m.Create(localMapping("test", &session.SSHConfig{Host: "example.com"}))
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

package tunnel

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func TestStatusString(t *testing.T) {
	tests := []struct {
		status Status
		want   string
	}{
		{StatusRunning, "Running"},
		{StatusStopped, "Stopped"},
		{StatusConnecting, "Connecting"},
		{StatusError, "Error"},
		{Status(99), "Unknown"},
	}
	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestTunnelTypeString(t *testing.T) {
	tests := []struct {
		tt   session.TunnelType
		want string
	}{
		{session.Local, "Local"},
		{session.Remote, "Remote"},
		{session.Dynamic, "Dynamic"},
		{session.TunnelType(99), "Unknown"},
	}
	for _, tt := range tests {
		if got := tt.tt.String(); got != tt.want {
			t.Errorf("TunnelType(%d).String() = %q, want %q", tt.tt, got, tt.want)
		}
	}
}

func newTestManager(executor session.Executor) *Manager {
	return NewManager(Dependencies{Executor: executor})
}

func TestTunnelObservesFailuresWithoutMonitor(t *testing.T) {
	for _, stop := range []bool{false, true} {
		exec := testutil.NewMockExecutor()
		manager := newTestManager(exec)
		tun, err := manager.Create("test", &session.SSHConfig{Host: "example.com"}, session.Local, "8080", "80")
		if err != nil {
			t.Fatal(err)
		}
		if tun.Snapshot().Status != StatusRunning {
			t.Fatal("initial Ready was not replayed")
		}
		conn := exec.GetLastConnection()
		if stop {
			conn.SetRunning(false)
		} else {
			conn.SetFailure(session.FailureSSHKeepalive, "connection reset")
		}
		snapshot := tun.Snapshot()
		if snapshot.Status != StatusError || snapshot.Error == "" {
			t.Fatalf("missing failure: %+v", snapshot)
		}
		conn.SetRunning(true)
		if tun.Snapshot().Status != StatusError {
			t.Fatal("late Ready revived a failed run")
		}
		manager.StopAll()
	}
}

func TestTunnelGetStatusAndError(t *testing.T) {
	tun := &Tunnel{
		id:      1,
		status:  StatusError,
		failure: &session.Failure{Code: session.FailureUnknown, Detail: "test error"},
	}

	if diff := cmp.Diff(tun.Snapshot().Status, StatusError); diff != "" {
		t.Errorf("GetStatus() mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(tun.Snapshot().Error, "test error"); diff != "" {
		t.Errorf("GetError() mismatch (-want +got):\n%s", diff)
	}
}

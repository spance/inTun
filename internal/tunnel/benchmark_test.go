package tunnel

import (
	"testing"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func BenchmarkRunLifecycle(b *testing.B) {
	// Do not retain previous connections in the mock during long runs.
	exec := &testutil.MockExecutor{ConnectFn: func(*session.SSHConfig, session.ForwardSpec) (*testutil.MockConnection, error) {
		return testutil.NewMockConnection(), nil
	}}
	m := NewManager(Dependencies{Executor: exec})
	req := CreateRequest{Name: "edge", Profile: &session.SSHConfig{Host: "edge.example.com", Port: "22", User: "test"},
		Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "127.0.0.1:8080", RemoteAddr: "127.0.0.1:80"}}
	b.ReportAllocs()
	for b.Loop() {
		tun, err := m.Create(req)
		if err != nil {
			b.Fatal(err)
		}
		if err = m.Restart(tun.ID()); err != nil {
			b.Fatal(err)
		}
		if err = m.Delete(tun.ID()); err != nil {
			b.Fatal(err)
		}
	}
}

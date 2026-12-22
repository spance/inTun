package tunnel

import (
	"testing"

	"github.com/spance/intun/internal/session"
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

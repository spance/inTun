package tunnel

import (
	"testing"

	"github.com/spance/intun/internal/platform"
	"github.com/spance/intun/internal/testutil"
)

func TestTunnelOwnsProfile(t *testing.T) {
	m := newTestManager(testutil.NewMockExecutor())
	defer m.StopAll()
	cfg := &platform.SSHConfig{
		Host: "example.com", IdentityFiles: []string{"original"},
		ProxyJumps: []platform.SSHConfig{{Host: "jump", IdentityFiles: []string{"jump-key"}}},
	}
	tun, err := m.Create("test", cfg, Local, "8080", "80")
	if err != nil {
		t.Fatal(err)
	}
	for name, external := range map[string]*platform.SSHConfig{
		"input": cfg, "accessor": tun.SSHConfig(), "snapshot": &m.List()[0].SSHConfig,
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

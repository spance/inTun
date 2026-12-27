package tunnel

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/testutil"
)

func TestHistoryAcrossInstances(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tunnel-history")
	first, second := OpenHistory(dir), OpenHistory(dir)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)

	cfg := session.SSHConfig{
		Host:         "history-host.example.com",
		User:         "history-user",
		Port:         "2222",
		IdentityFile: "identity-file-fixture",
	}
	const alias = "history-alias"
	udp := session.ForwardSpec{Type: session.Local, Protocol: session.UDP, LocalAddr: "5353", RemoteAddr: "53"}
	tcp := session.ForwardSpec{Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80"}
	updated := tcp
	updated.LocalAddr = "9090"
	start := time.Now()
	first.remember(alias, cfg, tcp, start)
	second.remember(alias, cfg, udp, start.Add(time.Second))
	first.remember(alias, cfg, updated, start.Add(2*time.Second))
	first.remember(alias, cfg, tcp, start)
	first.Close()
	second.Close()

	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Fatalf("saved files = %v, err = %v", files, err)
	}
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(dir, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{alias, cfg.Host, cfg.User, cfg.IdentityFile} {
			if strings.Contains(string(data), private) {
				t.Fatalf("unexpected SSH metadata %q in saved file", private)
			}
		}
		if runtime.GOOS != "windows" {
			info, err := file.Info()
			if err != nil {
				t.Fatal(err)
			}
			if mode := info.Mode().Perm(); mode&0077 != 0 {
				t.Fatalf("history file permissions = %o, want no group or other access", mode)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "invalid.json"), []byte("{invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	reopened := OpenHistory(dir)
	t.Cleanup(reopened.Close)
	if diff := cmp.Diff([]session.ForwardSpec{updated, udp}, reopened.recent(alias, cfg)); diff != "" {
		t.Fatalf("reopened history (-want +got):\n%s", diff)
	}
}

func TestHistorySameTickKeepsLatestMapping(t *testing.T) {
	dir := t.TempDir()
	h := OpenHistory(dir)
	t.Cleanup(h.Close)
	cfg := session.SSHConfig{Host: "example.com"}
	spec := session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"}
	now := time.Unix(100, 0)
	h.remember("lab", cfg, spec, now)
	udp := spec
	udp.Protocol = session.UDP
	h.remember("lab", cfg, udp, now)
	newer := spec
	newer.LocalAddr = "9090"
	h.remember("lab", cfg, newer, now)
	h.remember("lab", cfg, spec, now.Add(-time.Second))
	h.Close()
	reopened := OpenHistory(dir)
	t.Cleanup(reopened.Close)
	for _, history := range []*History{h, reopened} {
		if diff := cmp.Diff([]session.ForwardSpec{newer, udp}, history.recent("lab", cfg)); diff != "" {
			t.Fatalf("same-tick history (-want +got):\n%s", diff)
		}
	}
}

func TestHistoryScopesToSSHProfile(t *testing.T) {
	h := OpenHistory("")
	t.Cleanup(h.Close)
	cfg := session.SSHConfig{
		Host: "example.com", Port: "22", User: "alice",
		ProxyJumps: []session.SSHConfig{{Host: "jump.example.com", User: "bob"}},
	}
	spec := session.ForwardSpec{Type: session.Local, Protocol: session.TCP, LocalAddr: "8080", RemoteAddr: "80"}
	h.remember("work", cfg, spec, time.Now())

	for _, name := range []string{"alias", "host", "port", "user", "jump", "identity"} {
		t.Run(name, func(t *testing.T) {
			alias, profile := "work", cfg
			switch name {
			case "alias":
				alias = "other-work"
			case "host":
				profile.Host = "other.example.com"
			case "port":
				profile.Port = "2222"
			case "user":
				profile.User = "bob"
			case "jump":
				profile.ProxyJumps = nil
			case "identity":
				profile.IdentityFile = "other-key"
			}
			if found := len(h.recent(alias, profile)) == 1; found != (name == "identity") {
				t.Fatalf("history lookup after changing %s = %v", name, found)
			}
		})
	}
}

func TestManagerRemembersOnlyReadyForwards(t *testing.T) {
	exec := testutil.NewMockExecutor()
	history := OpenHistory("")
	t.Cleanup(history.Close)
	m := NewManager(Dependencies{Executor: exec, History: history})
	t.Cleanup(m.StopAll)
	cfg := &session.SSHConfig{Host: "example.com", Port: "22", User: "alice"}
	const name = "test"
	create := func(port string) *Tunnel {
		t.Helper()
		created, err := m.Create(CreateRequest{Name: name, Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: port, RemoteAddr: "80"}})
		if err != nil {
			t.Fatal(err)
		}
		return created
	}
	check := func(want session.ForwardSpec) {
		t.Helper()
		if diff := cmp.Diff([]session.ForwardSpec{want}, m.RecentForwards(name, *cfg)); diff != "" {
			t.Fatalf("history (-want +got):\n%s", diff)
		}
	}
	previous := create("8080").ForwardSpec()
	check(previous)

	var conn *testutil.MockConnection
	exec.ConnectFn = func(*session.SSHConfig, session.ForwardSpec) (*testutil.MockConnection, error) {
		conn = testutil.NewMockConnection()
		conn.SetRunning(false)
		return conn, nil
	}
	newer := create("9090")
	check(previous)
	conn.SetFailure(session.FailureSSHConnection, "test failure")
	check(previous)

	stale := conn
	if err := m.Restart(newer.ID()); err != nil {
		t.Fatal(err)
	}
	stale.SetRunning(true)
	stale.SetFailure(session.FailureSSHConnectionLost, "late close")
	if newer.Snapshot().Status != StatusConnecting {
		t.Fatal("old transport changed the new run")
	}
	check(previous)
	conn.SetRunning(true)
	check(newer.ForwardSpec())

	cancelled := create("10100")
	if err := m.Stop(cancelled.ID()); err != nil {
		t.Fatal(err)
	}
	conn.SetRunning(true)
	check(newer.ForwardSpec())
}

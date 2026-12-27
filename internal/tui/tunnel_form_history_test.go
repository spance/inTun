package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

func TestTunnelFormRestoresHistory(t *testing.T) {
	tests := []struct {
		name       string
		forward    session.ForwardSpec
		localInput string
		confirm    bool
		manualHost bool
	}{
		{name: "Local TCP", forward: session.ForwardSpec{Type: session.Local, Protocol: session.TCP, LocalAddr: "127.0.0.1:8080", RemoteAddr: "web.example.com:80"}},
		{name: "Local UDP", forward: session.ForwardSpec{Type: session.Local, Protocol: session.UDP, LocalAddr: "127.0.0.1:5353", RemoteAddr: "[2001:db8::1]:53"}},
		{name: "Remote TCP", forward: session.ForwardSpec{Type: session.Remote, Protocol: session.TCP, LocalAddr: "[::1]:8080", RemoteAddr: "127.0.0.1:80"}},
		{name: "Remote UDP", forward: session.ForwardSpec{Type: session.Remote, Protocol: session.UDP, LocalAddr: "127.0.0.1:53", RemoteAddr: "0.0.0.0:5353"}, confirm: true},
		{name: "Dynamic TCP", forward: session.ForwardSpec{Type: session.Dynamic, Protocol: session.TCP, LocalAddr: "127.0.0.1:1080"}, localInput: "1080", manualHost: true},
	}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var hosts []config.Host
			if !test.manualHost {
				hosts = []config.Host{{Name: "test", Hostname: "example.com", User: "alice", Port: "22"}}
			}
			selectHost := func(m Model) Model {
				m = updateModel(m, keyMsg("c"))
				if test.manualHost {
					m = updateModel(m, keyMsg("alice@example.com"))
				}
				return updateModel(m, keyEnter())
			}
			localInput := test.localInput
			if localInput == "" {
				localInput = test.forward.LocalAddr
			}
			dir := t.TempDir()
			history := tunnel.OpenHistory(dir)
			t.Cleanup(history.Close)
			initial := testModelWith(hosts, tunnel.Dependencies{History: history})
			initial = selectHost(initial)
			for range index {
				initial = updateModel(initial, keyDown())
			}
			initial = updateModel(initial, keyEnter())
			initial = updateModel(initial, keyMsg(localInput))
			initial = updateModel(initial, keyEnter())
			if test.forward.RemoteAddr != "" {
				initial = updateModel(initial, keyMsg(test.forward.RemoteAddr))
				initial = updateModel(initial, keyEnter())
			}
			if test.confirm {
				initial = updateModel(initial, keyEnter())
			}
			initial.manager.StopAll()
			history.Close()

			reopened := tunnel.OpenHistory(dir)
			t.Cleanup(reopened.Close)
			restarted := testModelWith(hosts, tunnel.Dependencies{History: reopened})
			restarted = selectHost(restarted)
			restarted = updateModel(restarted, keyEnter())
			if restarted.create.Forward().Type != test.forward.Type || restarted.create.Forward().Protocol != test.forward.Protocol {
				t.Fatalf("selected %s %s, want %s", restarted.create.Forward().Type, restarted.create.Forward().Protocol, test.name)
			}
			if restarted.create.Input() != localInput || !strings.Contains(stripANSI(restarted.View().Content), localInput) {
				t.Fatalf("first field = %q, want visible prefill %q", restarted.create.Input(), localInput)
			}
			restarted = updateModel(restarted, keyEnter())
			if test.forward.RemoteAddr != "" {
				if restarted.create.Input() != test.forward.RemoteAddr {
					t.Fatalf("second field = %q, want %q", restarted.create.Input(), test.forward.RemoteAddr)
				}
				restarted = updateModel(restarted, keyEnter())
			}
			if test.confirm {
				if !restarted.create.Confirming() || len(restarted.manager.List()) != 0 {
					t.Fatal("restored non-loopback Remote UDP bind must still require confirmation")
				}
				restarted = updateModel(restarted, keyEnter())
			}
			created := restarted.manager.List()
			if len(created) != 1 || created[0].Forward != test.forward {
				t.Fatalf("tunnels = %#v, want one with %+v", created, test.forward)
			}
		})
	}
}

func TestTunnelFormEditsAndIsolatesDefaults(t *testing.T) {
	hosts := []config.Host{
		{Name: "first", Hostname: "example.com", User: "alice", Port: "22"},
		{Name: "second", Hostname: "example.com", User: "bob", Port: "22"},
	}
	history := tunnel.OpenHistory("")
	t.Cleanup(history.Close)
	m := testModelWith(hosts, tunnel.Dependencies{History: history})
	cfg := &session.SSHConfig{Host: hosts[0].Hostname, User: hosts[0].User, Port: hosts[0].Port}
	if _, err := m.manager.Create(tunnel.CreateRequest{Name: "first", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, LocalAddr: "8080", RemoteAddr: "80"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.manager.Create(tunnel.CreateRequest{Name: "first", Profile: cfg, Forward: session.ForwardSpec{Type: session.Local, Protocol: session.UDP, LocalAddr: "5353", RemoteAddr: "53"}}); err != nil {
		t.Fatal(err)
	}
	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyUp())
	m = updateModel(m, keyEnter())
	if m.create.Forward().Protocol != session.TCP || m.create.Input() != "127.0.0.1:8080" {
		t.Fatalf("switching type should restore its own default, got %s %q", m.create.Forward().Protocol, m.create.Input())
	}
	clear := tea.KeyPressMsg(tea.Key{Code: 'u', Mod: tea.ModCtrl})
	m = updateModel(m, clear)
	m = updateModel(m, tea.PasteMsg{Content: "192.0.2.1:9090"})
	m = updateModel(m, keyEnter())
	if m.create.Input() != "127.0.0.1:80" {
		t.Fatalf("second field = %q, want its TCP default", m.create.Input())
	}
	m = updateModel(m, clear)
	m = updateModel(m, keyMsg("q"))
	m = updateModel(m, tea.PasteMsg{Content: "ueue.example.com:8080"})
	m = updateModel(m, keyEnter())
	created := m.manager.List()
	if len(created) != 3 || created[2].Forward.LocalAddr != "192.0.2.1:9090" || created[2].Forward.RemoteAddr != "queue.example.com:8080" {
		t.Fatalf("editing a preset should create the updated tunnel, got %#v", created)
	}

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyDown())
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())
	if m.create.Input() != "" || m.create.Forward().LocalAddr != "" || m.create.Forward().RemoteAddr != "" {
		t.Fatalf("address fields should be empty for another SSH profile, got %q %q %q", m.create.Input(), m.create.Forward().LocalAddr, m.create.Forward().RemoteAddr)
	}
}

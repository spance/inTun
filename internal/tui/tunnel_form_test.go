package tui

import (
	"strings"
	"testing"

	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
)

func TestModelPortInput(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())

	m = updateModel(m, keyMsg("8"))
	m = updateModel(m, keyMsg("0"))
	m = updateModel(m, keyMsg("8"))
	m = updateModel(m, keyMsg("0"))

	if m.create.form.input != "8080" {
		t.Errorf("portInput = %q, want %q", m.create.form.input, "8080")
	}

	m = updateModel(m, keyBackspace())
	if m.create.form.input != "808" {
		t.Errorf("after backspace, portInput = %q, want %q", m.create.form.input, "808")
	}
}

func TestModelPortInputPasteAddress(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())

	m = updateModel(m, keyMsg("127.0.0.1:5555"))
	if m.create.form.input != "127.0.0.1:5555" {
		t.Fatalf("local listen paste portInput = %q, want %q", m.create.form.input, "127.0.0.1:5555")
	}

	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("192.0.2.15:5551"))
	if m.create.form.input != "192.0.2.15:5551" {
		t.Fatalf("remote target paste portInput = %q, want %q", m.create.form.input, "192.0.2.15:5551")
	}
}

func TestModelDynamicPortInputPasteFiltersAddress(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())

	for i := 0; i < 4; i++ {
		m = updateModel(m, keyDown())
	}
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("127.0.0.1:1080"))

	if m.create.form.input != "1270011080" {
		t.Fatalf("dynamic paste portInput = %q, want only digits", m.create.form.input)
	}
}

func TestModelRejectsEmptyPortInput(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyEnter())

	if m.screen != ScreenInputPort {
		t.Errorf("screen = %v, want ScreenInputPort", m.screen)
	}
	if m.err == nil {
		t.Fatal("empty port input should set an error")
	}
	if got := len(m.manager.List()); got != 0 {
		t.Fatalf("tunnel count = %d, want 0", got)
	}
}

func TestModelDynamicTunnelPortInput(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())

	for i := 0; i < 4; i++ {
		m = updateModel(m, keyDown())
	}

	m = updateModel(m, keyEnter())
	if m.create.form.spec.Type != session.Dynamic {
		t.Errorf("selectedType = %v, want %v", m.create.form.spec.Type, session.Dynamic)
	}

	m = updateModel(m, keyMsg("1"))
	m = updateModel(m, keyMsg("0"))
	m = updateModel(m, keyMsg("8"))
	m = updateModel(m, keyMsg("0"))

	if m.create.form.input != "1080" {
		t.Errorf("portInput = %q, want %q", m.create.form.input, "1080")
	}
}

func TestModelCreatesLocalUDPTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyDown())
	m = updateModel(m, keyEnter())
	if m.create.form.spec.Type != session.Local || m.create.form.spec.Protocol != session.UDP {
		t.Fatalf("selection = %s/%s, want Local/UDP", m.create.form.spec.Type, m.create.form.spec.Protocol)
	}
	m = updateModel(m, keyMsg("5353"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("53"))
	m = updateModel(m, keyEnter())

	tunnels := m.manager.List()
	if len(tunnels) != 1 {
		t.Fatalf("tunnel count = %d, want 1", len(tunnels))
	}
	if tunnels[0].Forward.Protocol != session.UDP || tunnels[0].Forward.LocalAddr != "127.0.0.1:5353" || tunnels[0].Forward.RemoteAddr != "127.0.0.1:53" {
		t.Fatalf("UDP tunnel = %#v", tunnels[0])
	}
}

func TestModelCreatesRemoteUDPTunnel(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	for i := 0; i < 3; i++ {
		m = updateModel(m, keyDown())
	}
	m = updateModel(m, keyEnter())
	if m.create.form.spec.Type != session.Remote || m.create.form.spec.Protocol != session.UDP {
		t.Fatalf("selection = %s/%s, want Remote/UDP", m.create.form.spec.Type, m.create.form.spec.Protocol)
	}
	m = updateModel(m, keyMsg("53"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("5353"))
	m = updateModel(m, keyEnter())

	tunnels := m.manager.List()
	if len(tunnels) != 1 {
		t.Fatalf("tunnel count = %d, want 1", len(tunnels))
	}
	forward := tunnels[0].Forward
	if forward.Type != session.Remote || forward.Protocol != session.UDP || forward.LocalAddr != "127.0.0.1:53" || forward.RemoteAddr != "127.0.0.1:5353" {
		t.Fatalf("Remote UDP forward = %#v", forward)
	}
}

func TestModelConfirmsNonLoopbackRemoteUDPBind(t *testing.T) {
	hosts := []config.Host{{Name: "test", Hostname: "example.com", User: "user", Port: "22"}}
	m := newTestModel(hosts)
	m.width = 100
	m.height = 30

	m = updateModel(m, keyMsg("c"))
	m = updateModel(m, keyEnter())
	for i := 0; i < 3; i++ {
		m = updateModel(m, keyDown())
	}
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("53"))
	m = updateModel(m, keyEnter())
	m = updateModel(m, keyMsg("0.0.0.0:5353"))
	m = updateModel(m, keyEnter())

	if m.create.form.pending == nil {
		t.Fatal("non-loopback Remote UDP bind should require confirmation")
	}
	if len(m.manager.List()) != 0 {
		t.Fatal("Remote UDP tunnel should not be created before confirmation")
	}
	clean := stripANSI(m.View().Content)
	if !strings.Contains(clean, "Expose Remote UDP Port?") || !strings.Contains(clean, "0.0.0.0:5353") || !strings.Contains(clean, "127.0.0.1:53") {
		t.Fatalf("confirmation modal does not show operation direction and endpoints:\n%s", clean)
	}
	m = updateModel(m, keyMsg("y"))
	if m.create.form.pending != nil || m.screen != ScreenMain || len(m.manager.List()) != 1 {
		t.Fatalf("confirmed Remote UDP creation state = pending:%v screen:%v tunnels:%d", m.create.form.pending != nil, m.screen, len(m.manager.List()))
	}
}

func TestRemoteUDPBindConfirmationPolicy(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:5353", "[::1]:5353"} {
		if remoteUDPBindRequiresConfirmation(addr) {
			t.Fatalf("loopback bind %q should not require exposure confirmation", addr)
		}
	}
	for _, addr := range []string{"0.0.0.0:5353", "192.0.2.10:5353", "bad-address"} {
		if !remoteUDPBindRequiresConfirmation(addr) {
			t.Fatalf("non-loopback bind %q should require exposure confirmation", addr)
		}
	}
}

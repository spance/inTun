package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spance/intun/internal/session"
)

func TestJumpTokens(t *testing.T) {
	for _, c := range []struct{ token, host, user, port string }{
		{"bastion", "bastion", "", ""},
		{"dev@bastion:2222", "bastion", "dev", "2222"},
		{"[2001:db8::1]", "2001:db8::1", "", ""},
		{"dev@[2001:db8::1]:2222", "2001:db8::1", "dev", "2222"},
		{"2001:db8::1", "2001:db8::1", "", ""},
	} {
		h, u, p := parseJumpToken(c.token)
		if h != c.host || u != c.user || p != c.port {
			t.Errorf("%s: got host=%q user=%q port=%q", c.token, h, u, p)
		}
	}
}

func TestSSHConfigOwnsIdentitiesAndJumpChain(t *testing.T) {
	h := Host{Hostname: "target", IdentityFiles: []string{"key"},
		JumpHosts: []Host{{Hostname: "first", IdentityFiles: []string{"jump-key"}}, {Hostname: "second"}}}
	want := session.SSHConfig{Host: "target", IdentityFiles: []string{"key"},
		ProxyJumps: []session.SSHConfig{{Host: "first", IdentityFiles: []string{"jump-key"}}, {Host: "second"}}}
	got := h.SSHConfig()
	h.IdentityFiles[0] = "changed"
	h.JumpHosts[0].IdentityFiles[0] = "changed"
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatal(diff)
	}
}
